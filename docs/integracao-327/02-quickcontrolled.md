# Item 02 | QuickControlled | 28/12/2026

Base 100012d892c7bb5a937b058de200cb7922cfeef6. Integração testada aebf3970c8f70acdac1df5a25d1a88f21c7b0f4d.
Comparação das árvores Git com inventário lab-327-inventario-09-10-100012d e LAB vídeo lab-327-video-09-10-100012d em ba0cf438a9441829619e9b1a1084a3e4aba01ffe e cd215c80be247b6047c89c89535083c5617a5083, respectivamente.
Mesmos blobs nas quatro árvores: main.go (State.quickScan e State.scanRoots) 0517f5ea53160a0043f88d70876c6c9d6e0eb1dd e engine/scanner.go 6a4ac4ef35d5e8dacfe9f610860a92af34d26146.
TestBuild48QuickControlled já está no arquivo original de testes recuperado no item 01, blob 630a3e3eed51c8fe8937a9dab188c7b97ce00137. Verifica três arquivos temporários controlados, sem cancelamento nem erro. Não habilita o caminho paralelo opcional. Diferenças em parallel314_windows.go e scopeprogress/await.go fora do item 02, sem incorporação.
Registro documental somente, sem mudança no scanner ou nos testes. P-A fechado. Sem autorização dos itens seguintes.
Prova Windows [52215664111 tentativa 2](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52215664111/job/161471197918).

```text
2026-12-28T03:22:18.7114284Z --- PASS: TestBuild48QuickControlled (0.04s)
2026-12-28T03:22:18.7141423Z     build48_windows_test.go:46: Native cancellation confirmed in 31.1678ms
2026-12-28T03:22:18.7148110Z --- PASS: TestBuild48CancelActual (0.20s)
2026-12-28T03:22:18.7161145Z --- PASS: TestBuild48QuarantineRoundTrip (0.02s)
```
