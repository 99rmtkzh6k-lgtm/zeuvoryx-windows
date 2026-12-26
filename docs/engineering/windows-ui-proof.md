# Engineering Knowledge — Windows UI proof

Atualização: 2026-12-26. Escopo: apenas os testes Windows do ZEUVORYX; registro seletivo reutilizável, não cópia de documentação Microsoft.

| Regra técnica | Evidência ou referência |
| --- | --- |
| WebView2/STA: criação assíncrona e encerramento voluntário; distinguir janela observada de processo efetivamente terminado. | Provas AS-00, run 51953641945; `docs/LAB327-AS00-webview-close-root-cause.json`. |
| CDP: não repetir a mesma tentativa de porta loopback sem causa nova. | Run 51138216697 falhou; diagnóstico 51139653435 reproduziu ausência de endpoint em controle isolado, não prova falha do produto. Memorando MAIN 0bc833b65cc6d28b436465f77c89ff37bbd32a60. |
| UI Automation: consultar os padrões disponíveis em cada controle, usar ValuePattern/InvokePattern apenas quando suportados; cliente separado do processo de UI e MTA. | Microsoft Learn, consultado 2026-12-26: https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-threading e https://learn.microsoft.com/en-us/dotnet/framework/ui-automation/ui-automation-control-patterns-for-clients . Prova real instalada ainda pendente. |
| Conta padrão: Windows cria o ambiente e perfil desde nascimento do processo; nunca simular trocando variável no probe. | Microsoft Learn: https://learn.microsoft.com/windows/win32/api/winbase/nf-winbase-createprocesswithlogonw ; prova AS-00 51954844845. |
| Runtime local: cancelamento, Job, lease, porta e texto tardio são critérios independentes. | Run 51973214332, `docs/LAB327-AS01A-webview-evidence.json`. |
| Perfil RAM: somente o modelo verificado para o perfil real pode executar; não forçar Equilíbrio no EXE. | `zeuscore/resource.go`, `zeus_runtime_desktop_windows_amd64.go`. |

Não extrapolar CI para PC físico, assinatura, audição ou eficácia de segurança. Consultar novamente as fontes somente se requisitos, versões, interfaces ou evidências mudarem.
