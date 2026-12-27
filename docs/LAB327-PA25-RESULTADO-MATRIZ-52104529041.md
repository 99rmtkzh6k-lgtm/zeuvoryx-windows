# P-A.2 Item 5 — resultado da primeira matriz instalada (27/12/2026)

Run 52104529041, job 161113044215, commit 9e505561613c75046d35c4a432130e1f3b336943, evidência 17974990415 (somente JSON/TXT/log; sem executáveis). Resultado do job FAILURE; item 5 AMARELO.
SHA-256 do único instalador interno, 1931016621 bytes:
```
6ba0f9b8c383a0e003668ffddcb6d15de1b98af4840b7ec3d5c4c0bff539559b
```
SHA-256 do executável instalado:
```
6c9d8c86148bd36d8ba3815ede7f1fd5d4c4bcdba643d864eec5fcbe01f72563
```
- VERDE: composição de 567 arquivos, 566 idênticos à base autenticada, 12 imagens byte a byte, recursos PE originais e identidade do instalador.
- VERDE: rollback real do produto, MoveFile 183 após ClamAV/certs/clamav.crt com hash conferido; diálogo exato; exit 5; zero processos próprios do setup, raiz, marcador, registro e atalho ausentes. A obstrução vazia injetada foi removida pela sonda, o rollback pelo instalador.
- VERDE: recusa de raiz desconhecida sem violação do sentinela; instalação efetiva administrativa em Program Files, marcador, manifesto e integridade conferidos. Não prova instalação sem elevação.
- AMARELO: sonda do produto instalado em conta padrão iniciada, SID e ausência de grupo administrador checados antes de chamar CLI; interrupção na linha 95, NativeCommandError, diagnóstico scanplan workers=4 registrado em stderr; a sonda usa ErrorActionPreference Stop no Windows PowerShell 5.1. Não há exit code do scanner nem recibo JSON validado, logo não se comprova falha nem aprovação funcional do scanner. Código do produto não foi alterado para tratar isso.
- BRANCO no artefato desta run: CLI 100/3, consentimento e limpeza real, diretórios reais protegidos e TOCTOU, ACL do log entre contas, recuperação WebView2 e recibos, Build48/PR2, Zeus e llama-server, recursos/handles, zero órfãos do produto (distinto dos processos do instalador), reinstalação, desinstalação normal e preservação dos dados. PA2-LOG-01 segue VERDE internamente em 8d602a4.
- Comparação das leituras antes/depois do runner: Defender e preferências/exclusões (hashes) e Firewall iguais nos campos observados; tempo real, comportamento, tamper, IOAV, NIS já falsos. SmartScreen e SAC não reportaram valores. Microsoft AMARELO — AMBIENTE INADEQUADO; consumidor Windows 10/11 e SmartScreen/SAC BRANCOS. Nenhuma alteração de proteção.
- Causa imediata comprovada da interrupção: NativeCommandError no pipeline da sonda. Fonte Microsoft: about_Preference_Variables (Windows PowerShell 5.1), https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_preference_variables?view=powershell-5.1 ; about_Redirection, https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_Redirection . Proposta de decisão de engenharia própria: coletar stdout e stderr separadamente, checar código de saída e JSON/contagens exatas mantendo os demais guardas; não implementada.
- O instalador não foi exportado e o runner efêmero encerrou; não presumir possibilidade de recuperar ou reutilizar bytes do hash acima. Para outra matriz com novo artefato único e novo SHA (sem somar resultados de artefatos diferentes), aguardar autorização do idealizador. Nada de nova tentativa automática.
- MAIN 0bc833b65cc6d28b436465f77c89ff37bbd32a60, patrimônio a3f443a51ecc8c04ba5e32598a4ae0c877758e1f inalterados. Portão P-A FECHADO; download ATIVO; P-B NÃO INICIADO; EXE final BLOQUEADO. Auditoria geral somente ao fim de toda engenharia.
