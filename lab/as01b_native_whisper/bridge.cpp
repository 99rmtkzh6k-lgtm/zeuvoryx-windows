// Windows x64 LAB ABI. Caller supplies only protected, verified runtime paths.
// No audio files, network, child process, UI, or persistent transcription.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <whisper.h>
#include <cstdint>
#include <cstring>
#include <memory>
#include <string>
#include <vector>

using load_backends_fn = void (*)(const char *);
static bool abort_at(void *p) { return GetTickCount64() >= *static_cast<ULONGLONG*>(p); }
static void discard_log(enum ggml_log_level, const char *, void *) {}

struct Audio {
    std::vector<float> samples;
    ~Audio() { if (!samples.empty()) SecureZeroMemory(samples.data(),samples.size()*sizeof(float)); }
};

extern "C" __declspec(dllexport) int zvx_whisper_pcm(
    const wchar_t *bin, const char *bin_utf8, const char *model, const char *vad,
    const char *lang, const int16_t *pcm, size_t n, char *out, size_t cap, uint32_t budget_ms) {
    if (!bin || !bin_utf8 || !model || !vad || !lang || !pcm || !out || cap != 8193 ||
        n == 0 || n > 96000 || budget_ms == 0 || budget_ms > 25000 ||
        (strcmp(lang,"pt") != 0 && strcmp(lang,"en") != 0)) return 2;
    out[0]=0;
    ULONGLONG deadline=GetTickCount64()+budget_ms;
    try {
        const std::wstring folder(bin);
        // The verified release is the only allowed dependency search directory.
        const DWORD flags=LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|LOAD_LIBRARY_SEARCH_SYSTEM32;
        HMODULE ggml=LoadLibraryExW((folder+L"\\ggml.dll").c_str(),nullptr,flags);
        HMODULE lib=LoadLibraryExW((folder+L"\\whisper.dll").c_str(),nullptr,flags);
        if (!ggml || !lib) return 2;
        // The worker is single-use; keep library handles alive until process exit
        // because the backend registry retains function pointers.
        auto load_backends=reinterpret_cast<load_backends_fn>(GetProcAddress(ggml,"ggml_backend_load_all_from_path"));
        if (!load_backends) return 2;
#define RESOLVE(name) auto p_##name=reinterpret_cast<decltype(&name)>(GetProcAddress(lib,#name)); if (!p_##name) return 2
        RESOLVE(whisper_log_set);
        RESOLVE(whisper_vad_default_context_params);
        RESOLVE(whisper_vad_default_params);
        RESOLVE(whisper_vad_init_from_file_with_params);
        RESOLVE(whisper_vad_segments_from_samples);
        RESOLVE(whisper_vad_segments_n_segments);
        RESOLVE(whisper_vad_free_segments);
        RESOLVE(whisper_vad_free);
        RESOLVE(whisper_context_default_params);
        RESOLVE(whisper_init_from_file_with_params);
        RESOLVE(whisper_full_default_params);
        RESOLVE(whisper_full);
        RESOLVE(whisper_full_n_segments);
        RESOLVE(whisper_full_get_segment_text);
        RESOLVE(whisper_free);
#undef RESOLVE
        p_whisper_log_set(discard_log,nullptr);
        load_backends(bin_utf8);
        Audio audio;
        audio.samples.resize(n);
        for (size_t i=0;i<n;i++) audio.samples[i]=static_cast<float>(pcm[i])/32768.0f;

        auto vc=p_whisper_vad_default_context_params();
        vc.n_threads=2; vc.use_gpu=false;
        std::unique_ptr<whisper_vad_context,decltype(p_whisper_vad_free)> detector(
            p_whisper_vad_init_from_file_with_params(vad,vc),p_whisper_vad_free);
        if (!detector || abort_at(&deadline)) return 2;
        auto vp=p_whisper_vad_default_params();
        std::unique_ptr<whisper_vad_segments,decltype(p_whisper_vad_free_segments)> segments(
            p_whisper_vad_segments_from_samples(detector.get(),vp,audio.samples.data(),static_cast<int>(n)),p_whisper_vad_free_segments);
        if (!segments || abort_at(&deadline)) return 2;
        int count=p_whisper_vad_segments_n_segments(segments.get());
        segments.reset(); detector.reset();
        if (count<0) return 2;
        if (count==0) return 1; // Never initialize the decoder on no speech.
        // Exact original PCM, not VAD slices. Match the approved CLI parameters.
        auto cp=p_whisper_context_default_params();
        cp.use_gpu=false; cp.flash_attn=true;
        std::unique_ptr<whisper_context,decltype(p_whisper_free)> decoder(
            p_whisper_init_from_file_with_params(model,cp),p_whisper_free);
        if (!decoder || abort_at(&deadline)) return 2;
        auto p=p_whisper_full_default_params(WHISPER_SAMPLING_GREEDY);
        auto beam=p_whisper_full_default_params(WHISPER_SAMPLING_BEAM_SEARCH);
        p.strategy=beam.beam_search.beam_size>1?WHISPER_SAMPLING_BEAM_SEARCH:WHISPER_SAMPLING_GREEDY;
        p.beam_search.beam_size=beam.beam_search.beam_size;
        p.n_threads=2; p.language=lang; p.translate=false; p.detect_language=false;
        p.no_timestamps=true; p.print_realtime=false; p.print_progress=false;
        p.print_timestamps=false; p.print_special=false; p.vad=false;
        p.temperature=0.0f; p.temperature_inc=0.0f;
        p.entropy_thold=2.40f; p.logprob_thold=-1.0f; p.no_speech_thold=0.6f;
        p.thold_pt=0.01f; p.suppress_nst=false; p.initial_prompt="";
        p.abort_callback=abort_at; p.abort_callback_user_data=&deadline;
        if (p_whisper_full(decoder.get(),p,audio.samples.data(),static_cast<int>(n))!=0 || abort_at(&deadline)) return 2;
        int ns=p_whisper_full_n_segments(decoder.get());
        if(ns<0 || ns>512) return 2;
        size_t used=0;
        for(int i=0;i<ns;i++) {
            const char* t=p_whisper_full_get_segment_text(decoder.get(),i);
            if(!t) return 2;
            size_t len=strnlen_s(t,cap);
            if(len>=cap || len>cap-1-used) return 2;
            memcpy(out+used,t,len); used+=len;
        }
        out[used]=0;
        return used?0:1;
    } catch (...) { out[0]=0; return 2; }
}
