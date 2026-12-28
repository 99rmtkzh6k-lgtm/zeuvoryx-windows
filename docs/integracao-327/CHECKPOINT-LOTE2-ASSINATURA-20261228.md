# ZEUVORYX LAB327 — checkpoint fechado e travado do lote 2 (28/12/2026)

## Ordem e escopo
Autorização expressa de Leonardo Botelho, 28/12/2026: **somente** corrigir rolagem da navegação lateral em janela simultaneamente estreita e baixa, equivalente ao viewport de escala 150%; preservar botões, ordem, funções e desenho nos tamanhos normais. Não reabrir etapas aprovadas. Após prova verde travar etapa e roteiro confirmado. Destrava somente por autorização explícita do idealizador, motivo comprovado, novo checkpoint preservando anteriores. Nenhum EXE final, nenhuma imagem original modificada, nenhuma promoção.

## Cadeia de custódia (não apagar)
- Checkpoint anterior vermelho `9aee695b8ef9a2ef6d26928349698e88f242d975`: [mapa histórico](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/blob/9aee695b8ef9a2ef6d26928349698e88f242d975/docs/integracao-327/MAPA-OFICIAL-RETOMADA.md), falha real viewport 597×394, main de 20 px, rodapé sobreposto.
- Commit técnico corrigido `e66a940c16b9296356522ec0ba1d8eca35840ffd`; [comparação](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/compare/9aee695b8ef9a2ef6d26928349698e88f242d975...e66a940c16b9296356522ec0ba1d8eca35840ffd). Somente cinco linhas CSS adicionadas (media query largura ≤720 e altura ≤470 CSS px, max-height 40vh, overflow-y auto), ampliação de sonda e workflow; nenhuma outra alteração de produto. Biblioteca consultada UI-006/013/014/015, MS-002/003/004/011/020, windows-ui-proof. 
- [Run 52403088198](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52403088198), job 162096229677, SUCCESS. TestSignatureCNative PASS 0,02 s; TestSignatureCWebView PASS 18,49 s. [Artefato 18094334587](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52403088198/artifacts/18094334587), 58.456 bytes, digest GitHub `sha256:7501c0c1cb0c1fcc4430142f9c0896ec846de4528ac604c7b0d4132fb3d9f1f1`. PNG nativo `signature-2027-narrow.png`, SHA-256 `fe5f552d78a50670326ce2c2fb4310f8bfa149212345ad2fbcf0f222c3c4f9bd`; captura produzida pelo gate, não vistoria visual manual nesta rodada. 
- Arte original autenticada (SHA-256 aa51d43e6b1cffd4e1b192cc4aa8bc62c9a5c902b4fd1ff0dbc47839d35799e0, 493.800 bytes), recusa de ausente/adulterada, chunks limitados. Ano local real 2026; virada simulada por relógio nativo injetado exclusivamente em teste, 2026→2027; **zero pixels alterados fora da região autorizada**, alterações internas 705/705/222 nos comparativos original→2026/original→2027/2026→2027. Não ajustar relógio do Windows. Contraste do texto ≥4,5:1, ano acessível, proporção preservada, rolagem central e navegação verificadas.
- Viewports nativos redimensionados; DPI físico observado 96, não se declarar prova de DPI físico 125/150%. Dados:

| Viewport CSS | Correção ativa | Altura navegação | Altura main | Arte |
|---|---|---:|---:|---:|
| 904×611 | Não | 611 | 498 | 104 |
| 720×481 | Não | 301 | 90 | 82 |
| 597×394 | Sim | 157 | 165 | 64 |
| 597×611 | Não | 334 | 165 | 104 |
| 904×611 (retorno) | Não | 611 | 498 | 104 |

Na condição menor, scrollHeight 334, clientHeight 157, rolagem real 177 pixels, último botão alcançável e focalizável, ordem/labels preservados. Nenhuma sobreposição. Em estreita alta overflow visible preservado; normal wide overflow auto pré-existente.
- **Build48 original 3/3:** QuickControlled 0,03 s; CancelActual 0,18 s; QuarantineRoundTrip 0,02 s. Proteções observadas antes/depois idênticas SHA-256 becbe3865275e1acce7926f2e3d656d3b2b61236b42a6f280959c143ceae6751; limitação histórica Windows Server, consumidor com proteções completas/homologação física pendentes. Nenhum enfraquecimento ou EXE final.
- MAIN 0bc833b65cc6d28b436465f77c89ff37bbd32a60; candidato ba1e9e3cc5722e7b5d4e8dd5888addd29fc7c810; patrimônio a3f443a51ecc8c04ba5e32598a4ae0c877758e1f; galeria, Build48, P-A, Hades e A1 mantidos conforme travas originais.

## Trava do lote 2 — VERDE individual LAB, 2/2
Pin nominal de C e assinatura (blob Git no commit técnico):
| Arquivo | Blob |
|---|---|
| `lab/signature-c/signature.css` | `ca05aa323ad9c51a1a90f6d2bbabd1ba7b2e1629` |
| `lab/signature-c/signature.js` | `b39ece68074037f8cf2d934818bacc7d2ac68925` |
| `desktop_windows.go` | `57382f1d30e5ad4ea0317e28405f34f454aff04c` |
| `lab/integracao327/zeus_c.py` | `b60ef8ade527079e82b0db88f6d6d74321356cfa` |
| `.github/workflows/lab327-signature-c.yml` | `5be1a1b68e9bd72951e6efbbfa20e26477d12fb2` |
| `signature_c_windows.go` | `532a21db8c031dc6cda85ad67fe245b73009dbc2` |
| `.github/workflows/lab327-zeus-c.yml` | `8507751553d7d9887b0fb37a54f7c3610da25ea9` |
| `signature_c_windows_test.go` | `7ddf3f727ab6e0f5476ef31b6dfbed156ea56d6c` |
| `desktop.html` | `9f782062a691c08f2d4ba829cedba6fd4d9c10ec` |
| `lab/signature-c/brasao.webp` | `fb84be4057d5191728359bbcabfd37342fbe92ac` |
| `zeuvoryx_brand.jpg` | `4eedd89bc02666afd1f60345b5cb89adc98baf76` |

**Proibido alterar ou reabrir** os arquivos/políticas e provas fechadas, inclusive os dois arquivos compartilhados da interface acima, sem autorização expressa do idealizador para a necessidade específica, prova do motivo e novo checkpoint cumulativo sem excluir o anterior. Consultar é permitido. Em etapa futura, se uma alteração em arquivo compartilhado congelado se mostrar necessária, PARAR antes de mudar. Inclusão no pacote completo e homologação física ainda não demonstradas; a prova individual não substitui a validação cumulativa.

## Próxima etapa confirmada e roteiro travado
**Lote 3 — tela nativa anterior ao WebView2, Confirmar/Cancelar, Enter/Esc, arte original de tela segura, anos já existentes dinâmicos, DPI 100/125/150.** Não iniciada nem alterada neste checkpoint. Não antecipar D, E ou F. Executar apenas quando retomado pelo idealizador, conforme mapa oficial, sem modificar itens travados; se dúvida, impossibilidade, erro ou necessidade de liberar trava, parar e solicitar autorização mediante evidência. EXE final bloqueado.
