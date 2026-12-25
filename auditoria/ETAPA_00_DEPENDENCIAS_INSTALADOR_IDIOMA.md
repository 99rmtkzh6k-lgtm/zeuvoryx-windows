# Etapa 00 — dependências, instalador e idioma

Comparação estática Git bf633fe1 versus ZIP autenticado 17773989615. Nenhum teste executado.

| Arquivo | Decisão | Evidência e risco | Requisito | Teste futuro |
|---|---|---|---|---|
| go.mod | Manter gerado condicionado | go 1.23 mantido; adicionados go-webview2 56598839c808, go-winloader c1995be93bd1, x/sys beda7e5e158e; toolchain efetiva U | REQ-038, BUILD-003/004 | go mod verify, SBOM, auditoria dependências e toolchain |
| setup309.iss | Mesclar seletivo | 3.0.10→3.0.27; inclui ClassicsRoom, clamav, third-party, media-verifier e termos; lowest preservado; AppId/mutex/diretório Lab303 persistem; apenas idioma pt-BR; autostart sem unchecked explícito; IsSignedUpdate apenas verifica parâmetro ZEUVORYXUPDATE | REQ-026/030/033/037/038 | instalação limpa, atualização assinada e negativa, consentimento autostart, idiomas, manifesto, desinstalação, instância única |
| language_windows.go | Manter gerado | formatação alterada; auto/pt-BR/en-US/es-ES, fallback inglês, language.txt e limite 32 bytes preservados; idioma Zeus não comprovado | REQ-037 | testes de idioma Windows, persistência e fallback; teste separado Zeus PT/EN/ES |

74 diferenças comuns: 3 revisadas neste bloco, 71 pendentes. Não reduzir 107 P0/26 P1 apenas por presença de código. Nenhuma alteração funcional.
