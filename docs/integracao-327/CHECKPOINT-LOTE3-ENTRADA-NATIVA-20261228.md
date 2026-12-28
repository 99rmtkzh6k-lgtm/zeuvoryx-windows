# ZEUVORYX SHIELD — checkpoint LOTE 3 entrada nativa

## Lote 3 — VERDE individual LAB, 1/1 — 28/12/2026
- Commit técnico `3546a68b933dd94b67da492a893a2d12cf3f83a5`, filho direto do checkpoint anterior `2958c924e2c383e6ed122432d4fc9cb03ec2cde3`. [Run 52405488514](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52405488514), job 162104270862 SUCCESS; [artefato 18095168193](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52405488514/artifacts/18095168193), 1.830.725 bytes, digest GitHub `sha256:1c4c3fe667bacfd80104f0d3c6e2ffa6709b16b60f8232db3920bf3c8cae343f`, expirável em 28/03/2027. Só recibos e capturas; nenhum EXE final.
- Tela Win32 nativa anterior a scanner/estado/WebView2 no caminho interativo, sem alteração das rotas CLI e sem alterar os arquivos da interface congelada. Verificação de ordem de código mais prova de decisão nativa afirmativa seguida de WebView2 real no produto em harness; não equivale a uma execução de EXE final. Controles BUTTON Windows Confirmar e Cancelar reais, acionados via mensagens Win32 no HWND de teste, Enter/Esc/Tab/fechar testados, negativo de Cancelar confirmado. TestNativeEntryPixels PASS 0,11 s; TestNativeEntryActualControls PASS 7,69 s; TestNativeEntryBeforeWebView PASS 7,90 s. Sem alegar teste com teclado/mouse físico.
- Arte WEBP aprovada `a5cb8782-6285-c90d-e41e-1bc8e4f6b0af.webp`, Library versão 0, 207.590 bytes, 1200×1536, SHA-256 `ae2a59dce78b4d524a49bed4db69c788ec5d44edac749747d037f02c2c15a4ba`. Cópia byte a byte `lab/native-entry/screen.webp`. Cache separado lossless de pixels RGB decodificados (não substitui nem altera original), 5.529.600 bytes, SHA-256 `fd2dadcee3c1aa5ac2be04ea6f2185838c1ca5de43f55fb3ceca9ebdb027aa5c`; zlib 2.029.539 bytes, SHA-256 `f9bf4b073f1a90431eb4c9b7d2d816fb1d02fdea00c0b62a79127fc733f8ebbb`. Sem dependência de codec WebP opcional do Windows; verificador de reprodução em leitura. Ausência da fonte, adulteração da fonte/cache e ano inválido recusados.
- Ano civil local Windows conferido; virada 2026→2027 simulada no relógio nativo exclusivo de teste, atualizada por WM_TIMER, sem modificar relógio Windows. Zero pixels externos às duas ROIs autorizadas; contagens internas original→2026 [290,1177], original→2027 [290,1177], 2026→2027 [16,84]. Arte original preservada.
- DPI: teste na janela Win32 real do tratamento de mensagens WM_DPICHANGED de 96/120/144 (100/125/150%), arte contida e controles acessíveis geometricamente, três PNG nativos gerados. O monitor do runner era fisicamente 96 DPI; não houve mudança real da escala do sistema para 125/150% nem inspeção visual manual dos PNG nesta rodada. Homologação nesses DPIs físicos permanece necessária na validação cumulativa/cliente, sem reabrir este escopo LAB por conta própria.

| Mensagem DPI | Janela externa px | SHA-256 PNG |
|---|---|---|
| 96 | 420×580 | `2477bb3ea47dcca0ba972eebf810f990dcc711fa35562f687ebca09ba46576ad` |
| 120 | 525×720 | `a6d3205d091e1eced152faf6c379423c78e1994301ae8829b72499708a0ecf02` |
| 144 | 630×720 | `82627c47e897972d8118dfd8b3b23d1afb308fdc461f36ee0c1889b5e39289ef` |

- Build48 original **3/3**: QuickControlled 0,02 s, CancelActual 0,17 s, QuarantineRoundTrip 0,02 s. Estado observado de proteção antes/depois idêntico SHA-256 `becbe3865275e1acce7926f2e3d656d3b2b61236b42a6f280959c143ceae6751`; runner Server não é homologação consumidor. Guardas de galeria, P-A, Hades, Build48 e arquivos de C/assinatura passaram. Comparação pós-execução confirmada: MAIN, candidato e patrimônio idênticos aos SHAs de trava. Nenhuma promoção, reconstrução, assinatura ou geração EXE final.
- Biblioteca Windows consultada: auditoria/06_INTERFACE_IDENTIDADE.md, auditoria/07_MICROSOFT_SEGURANCA.md, docs/engineering/windows-ui-proof.md; documentação Microsoft Learn WM_DPICHANGED, SetThreadDpiAwarenessContext, owner-drawn buttons, WebP WIC opcional. Decisão: Win32 PMv2 por thread e superfície RGB auxiliar sem alteração da arte aprovada.

## Pin nominal da etapa individual LAB
| Arquivo | Blob Git |
|---|---|
| `native_entry_windows.go` | `23b62397bafb89cafb78eac760bf7edc7f1104ed` |
| `native_entry_other.go` | `308b410bed4a3bb85d10b0a4696dce6663e5a328` |
| `main.go` | `f51ac2a4f797269795138fda13fcbbdc6ab7bd6b` |
| `native_entry_windows_test.go` | `c209d2cb28e247d91c56a95271b6ab4a9f996d18` |
| `lab/native-entry/verify_cache.py` | `72ba084e12328b5cc4a56d4888307b0d1d71d2a8` |
| `.github/workflows/lab327-native-entry.yml` | `06a294aef19e51f94c16b69f06184577e2b54a72` |
| `lab/native-entry/screen.webp` | `bafc708522bfbc9b12bf8da88d9ba8fba240f6f3` |
| `lab/native-entry/screen.rgb.zlib` | `559250d772623d2664c36ceaf76678e08f9b5a7b` |

**Trava:** os arquivos/pins acima e os de todos os checkpoints anteriores estão fechados. Consulta permitida; alteração ou retorno só com autorização expressa do idealizador mediante prova de necessidade, novo checkpoint preservando o anterior. MAIN, candidato, patrimônio, 12 imagens, P-A, A1, Hades e EXE final permanecem bloqueados. [Checkpoint anterior](CHECKPOINT-LOTE2-ASSINATURA-20261228.md).

## Próxima etapa confirmada, roteiro travado e não iniciado
Lote 4 D, primeira etapa: inicialização opt-in HKCU desligada por padrão, respeitar desativação Windows e preparar caminho de logon quieto; demais etapas bandeja quieta e instância única local seguem a ordem oficial. Não iniciar automaticamente, nem modificar arquivo já congelado (incluindo main.go) sem pedir autorização com prova de necessidade. Não antecipar E ou F. EXE final bloqueado.
