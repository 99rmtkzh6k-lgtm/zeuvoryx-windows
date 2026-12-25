# Rodada 8 — Arquitetura e desempenho — 24/12/2026

Base 4f59d041795b509a405cf13ab46e3bf5cff2ac4f. 109 IDs anteriores + 21 novos = 130. Nenhum teste novo, compilação ou mudança de produto. go.mod histórico relido; demais requisitos são reconciliação documental, não prova de integração. H histórico; V verificado; P planejado; I implementado; T testado; F falha; R regressão; A aprovado como requisito; X excluído; U não verificado. Causas dos travamentos U.

## Referências técnicas para implementação (não consultadas nesta rodada)
- https://go.dev/dl/
- https://go.dev/doc/toolchain
- https://go.dev/ref/mod
- https://go.dev/doc/diagnostics
- https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/process-related-events
- https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects
- https://learn.microsoft.com/en-us/windows/win32/etw/about-event-tracing

## Matriz
| ID | Item | Classe | Correção cumulativa | Aceitação isolada | Aceitação física | Risco |
|---|---|---|---|---|---|---|
| ARCH-001 | Toolchain Go | V/P/U | go.mod histórico declara go 1.23, blob 4ab7b20e2ace9a23c319a6084e2c297b2b03eb32; não comprova compilador real. Fixar versão oficial suportada e checksum; registrar go version e GOOS/GOARCH | Verificar versão e ambiente reproduzível | Conferir metadados do binário futuro | P0 |
| ARCH-002 | Flags e build | A/P/U | Registrar flags e CGO; -trimpath para caminhos reproduzíveis; sem UPX/ofuscação; não alterar flags para escapar de detecção | Comparar manifestos e builds limpas | Validar pacote com proteções ativas | P0 |
| ARCH-003 | Dependências e SBOM | A/P/U | Fixar módulos e ferramentas, go mod verify, inventário Go/nativo/WebView2/ClamAV/modelos/ativos e licenças; SBOM por artefato | Verificar hashes, dependências e vulnerabilidades | Comparar SBOM com pacote instalado | P0 |
| ARCH-004 | Isolamento scanner | H/A/P/U | Preservar Build48 e cancelamento; scanner não depende de UI, voz, LLM ou mídia; avaliar IPC com timeout e mensagens limitadas | Falha de cada auxiliar e fila saturada | Scan ativo durante queda auxiliar | P0 |
| ARCH-005 | WebView2 ciclo de vida | H/A/P/U | Coordenar ProcessFailed/BrowserProcessExited, fechar controles próprios, recuperar UI sem perder scan; E2/E3 abertos | Eventos duplicados, timeout e recuperação | Ciclos abrir/fechar e queda durante scan | P0 |
| ARCH-006 | Processos e Job Objects | A/P/U | Inventariar árvore própria scanner/Zeus/Classics/voz/ClamAV; usar Job Objects apenas quando compatível e sob propriedade; não atribuir processos compartilhados nem matar Edge alheio | Falha de associação, job preexistente e encerramento | Verificar PID, criação, handles e ausência de órfãos próprios | P0 |
| ARCH-007 | Concorrência e filas | V/P/U | Preservar SCAN-013; workers limitados, backpressure, prioridade scanner, coalescer progresso sem perder terminal; cancelamento propagado | Race, fila cheia, produtor bloqueado e cancelamento | Stress simultâneo scanner e mídia | P0 |
| ARCH-008 | Orçamento global memória | A/P/U | Modelo M=base+workers*(buffer+overhead)+fila*entrada+auxiliares; contabilizar processos e memória compartilhada sem somar RSS como memória física exclusiva; pressão reduz auxiliares antes do scanner | Limites, alocação recusada e fallback | Medir commit, working set privado, heap e memória disponível | P0 |
| ARCH-009 | Perfil 4GB ECO | A/P/U | Sem Qwen; Vosk sob demanda, voz SAPI curta, balão durante vídeo; limitar mídia e buffers sem sacrificar voz | Seleção de perfil e pressão simulada | Máquina 4GB, offline, scan e voz | P0 |
| ARCH-010 | Perfil 8GB Equilíbrio | A/P/U | Qwen2.5 0.5B Q4_K_M sob orçamento, Vosk sob demanda, SAPI; fallback determinístico | Carregamento, timeout e descarregamento | Máquina 8GB com scan e Zeus | P0 |
| ARCH-011 | Perfil 16GB+ Completo | A/P/U | Qwen2.5 1.5B Q4, Vosk por intenção, SAPI/Piper opcional; respeitar orçamento e recuperação texto | Pressão, falha modelo e voz | Máquina 16GB+ com módulos simultâneos | P0 |
| ARCH-012 | CPU e RAM repouso/scan | A/P/U | Medir CPU por processo e total, normalizar por núcleos; working set privado, commit e heap; registrar baseline Windows e Defender sem desativar | Validar coleta e unidades | Repouso estabilizado e scan corpus fixo, comparar perfis | P1 |
| ARCH-013 | Abertura e fechamento | A/P/U | Medir início até UI interativa e fechamento até cessar processos próprios; separar frio/quente e primeira abertura | Instrumentar marcadores e timeout | Cinco ciclos frio/quente por perfil; registrar mediana e máximo | P1 |
| ARCH-014 | Cancelamento e latência UI | H/A/P/U | Preservar gate controlado <=2s Build48; metas internas UI <200ms e reconhecimento cancelamento <500ms propostas, não requisitos Microsoft nem PASS; medir cessação efetiva separadamente | Fila saturada, leitura bloqueada e evento terminal | Medir clique até feedback e último trabalho próprio | P0 |
| ARCH-015 | Handles threads processos | A/P/U | Contar handles, threads, goroutines e processos por PID e criação; detectar tendência de crescimento, não exigir zero recursos de terceiros | Ciclos e falha injetada | Baseline, pico e pós-fechamento em cinco ciclos | P0 |
| ARCH-016 | IO e rede | A/P/U | Medir bytes/latência disco e rede por processo quando disponível; separar cache, corpus, mídia e atualização; offline sem polling excessivo | Rede ausente, disco lento e timeout | ETW/contadores com corpus fixo e rede controlada | P1 |
| ARCH-017 | Histórico 3.0.5 queda 24s | H/F/U/P | Relato histórico de queda após 24s; recuperar log, versão, hash e contexto; causa não comprovada, não confundir com falha posterior | Reproduzir cenário somente com artefato autorizado e seguro | VM isolada, WER/ETW, registrar tempo e evidência causal | P0 |
| ARCH-018 | Histórico pós IA/Classics | H/F/U/P | Relato de travamento após integração e scan rápido; hipóteses independentes: pressão memória, fila, WebView2, voz, mídia, I/O ou bloqueio Defender; nenhuma causa provada | Uma variável por experimento, controle negativo | Reproduzir em matriz incremental e correlacionar eventos | P0 |
| ARCH-019 | Matriz isolamento incremental | A/P/U | A scanner só; B A+UI; C B+Zeus; D B+Classics; E B+Zeus+Classics+voz+ClamAV; F E com queda individual de auxiliar. Manter corpus, perfil, versão e condições iguais; não remover módulos do produto final | Executar harness por cenário e comparar deltas | Repetir cada cenário por perfil 4/8/16GB, registrar falhas e recuperação | P0 |
| ARCH-020 | Método e hardware | A/P/U | Registrar CPU/modelo/núcleos, RAM, disco, Windows/build, WebView2, Defender, energia, temperatura, corpus/hash, versão/commit, cache e rede; cinco repetições por cenário, mediana/máximo e dados brutos; p95 apenas com amostra adequada | Validar esquema e relógio monotônico | Executar em hardware real e VM identificados, sem misturar resultados | P0 |
| ARCH-021 | Gates e regressão | H/A/P/U | A1/E2/E3 e scanner Build48 preservados; nenhuma aprovação por simulação; uma hipótese/alteração/resultado, 2–3 ciclos antes de reavaliar; regressão reabre item com evidência | Comparar baseline e candidato, preservar logs | Aceitação física com idealizador antes de release | P0 |
