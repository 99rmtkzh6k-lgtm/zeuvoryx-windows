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

### Aprendizado do gate 51975424409

O preflight WinForms de 26/12/2026 atingiu janela visível e conta padrão, mas o campo de edição não foi encontrado por Name/AutomationId/ControlType. Não presumir que o nome de campo de código é exposto pelo provider. Para fixture própria, determinar a identidade por HWND real declarado por seus controles e confirmar PID/parentesco antes de acessar o elemento; verificar padrões e resultado efetivo. Microsoft Learn, consultado 26/12/2026: https://learn.microsoft.com/en-us/dotnet/api/system.windows.automation.automationelement.fromhandle . Correção ainda requer prova CI; nenhum fallback de identidade para o EXE real.

### Resultado da correção de identidade — run 51976919477

Identidade direta por HWND corrigiu a seleção, mas o provider devolveu Pane/patterns=[] inclusive para EDIT e BUTTON reais. O mesmo gate permanece vermelho; não repetir por nome, tipo, tempo de espera ou troca de flags sem prova. Causa interna desconhecida; capacidade UIA de WebView2 instalado ainda não testada. Diagnóstico comparativo leve de provider antes de qualquer novo pacote. Recibo 17923113634.

### Comparação efetiva do provedor — run 51978896025

Diagnóstico isolado, 8/8 etapas, remete a docs/LAB327-AS01A-provider-diagnostic.json. UIA clássico não apresentou Value/Invoke nos quatro controles em ambos os contextos, MSAA apresentou roles/valores/ações. WebView2 UIA expôs Document/Edit/Button na conta runner, mas não no snapshot da conta padrão; nesta, MSAA Document (role 15) retornou quatro filhos. Não presumir incompatibilidade permanente; provar ações da fixture no token padrão antes de exigir produto. Referências MSAA consultadas 26/12/2026: https://learn.microsoft.com/windows/win32/api/oleacc/nf-oleacc-accessibleobjectfromwindow e https://learn.microsoft.com/en-us/windows/win32/api/oleacc/nf-oleacc-iaccessible-get_accrole .

### Prova de ação sob conta padrão — run 51980456004

Primeira ação (51980216992): UIA disponibilizou Edit/Button na primeira consulta, porém leitura imediata após SetValue não coincidiu. Correção única com reencontro e leitura de ValuePattern por até 5 s, sem segunda escrita: run 51980456004 SUCCESS 8/8; valor confirmado em 29 ms, 1 consulta, InvokePattern acionou o DOM real e recibo Go confirmou resultado e PID; fechamento normal. Não concluir causa interna nem exigir MSAA neste caminho, pois não foi acionado. Reutilizar fixture e consulta fresca no gate instalado. Evidência: docs/LAB327-AS01A-provider-action.json; MSAA traversal referência Microsoft Learn https://learn.microsoft.com/en-us/windows/win32/api/oleacc/nf-oleacc-accessiblechildren .

### Prova instalada 51982499800

Preflight oficial WebView2 PASS, leitura fresca 34 ms; EXE instalado realmente expõe UIA (82 descendentes). zCompanionToggle (Talk) enabled ControlType.Button oferece ExpandCollapse e ScrollItem, não Invoke. Usar Expand uma vez com estado inicial Collapsed e leitura fresca Expanded, antes de editar; validar fixture aria-expanded equivalente no preflight. Microsoft Learn: https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-implementingexpandcollapse . Não extrapolar para controles seguintes ainda não observados.

### Gate instalado 51983256932 — aprendizagem

ExpandCollapse exato no zCompanionToggle, escrita fresca nome/perguntas (76/77/83 ms), fato Brasília/IBGE e fallback real na janela instalada. Perfil completo observado com 16 GiB físicos; manifesto disponibiliza somente balanced 0.5B. Não inferir geração positiva no EXE a partir de teste nativo verde. Provisionar modelo correspondente à política real sem alterar limiares ou forçar perfil. Ver docs/LAB327-AS01A-installed-lifecycle-evidence.json.


### WSIM (LAB327) — falha de invocação distinta da seleção, 30/12/2026
Run [52753636916](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/actions/runs/52753636916), job 163276549259: STA observado, seleção literal MenuItem Select Windows Image... comprovada, duas representações idênticas da mesma identidade; InvokePattern.Invoke e FindAll posterior expiraram (COM 0x80131505). Não concluir se diálogo foi aberto ou se STA causou o bloqueio. [Microsoft InvokePattern.Invoke](https://learn.microsoft.com/en-us/dotnet/api/system.windows.automation.invokepattern.invoke?view=netframework-4.8.1) documenta que bloqueio por modalidade depende do provider e pode exigir auxiliar separado; [IInvokeProvider::Invoke](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationcore/nf-uiautomationcore-iinvokeprovider-invoke) descreve obrigação de retorno não bloqueante; [UI Automation threading](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-threading) orienta thread sem UI e atenção à afinidade COM. Antes de repetir ação, testemunha Win32 sem COM/UIA independente do actor, PID/TID/owner/visibilidade/enabled e baseline anterior à única invocação. Janela owned nova com main desabilitado é evidência compatível com modal, não prova de diálogo específico. Sem mudar STA/MTA por presunção, sem segunda invocação, sem timeout ampliado. [Candidato e estudo privado](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/blob/df4aeb87845cabd3e21f7bc0272b8840d9e72f23/lot5/WSIM-COM-DIAGNOSTICO-TESTEMUNHA.md): 16/16 testes locais sintéticos de classificação, Win32 real não executado. Não usar como prova do produto ou de schema.


### WSIM — linha de base de menu e testemunha nativa, 30/12/2026
[Run 52758890454](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/actions/runs/52758890454/job/163294279704#step:5:243): instalação condicional oficial PASS, WSIM AMD64 assinado e STA/seletor PASS; testemunha interrompeu antes de Invoke por janela visível owned preexistente. A ordem anterior abria File antes de capturar baseline e rejeitava a janela sem gravar identidade/classe; não há prova de que fosse menu ou diálogo. Microsoft Learn [classes do sistema](https://learn.microsoft.com/en-us/windows/win32/winmsg/about-window-classes) distingue classe de menu #32768 e caixa de diálogo #32770; [GetClassName](https://learn.microsoft.com/windows/win32/api/winuser/nf-winuser-getclassname) permite conferir classe observada. Não atribuir classe por hipótese. Novo diagnóstico independente: três amostras estáveis antes e três após abertura de File/resolução read-only do alvo, recibos PID/TID/HWND/owner/classe/visible/enabled e sessão; main habilitada e imutável, sem janela owned anterior, exatamente uma janela nova ou recém-visível, sem mudança alheia, classe oficial #32768 para classificar menu nativo; custom/diálogo/ambiguidade falham fechados com observações emitidas. Sem Invoke do item alvo, sem inferir schema. [Candidato privado](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/commit/19115edd57950ea719ae55e292cb27e302021f75): 23 testes sintéticos novos + 20 replays existentes e 8 pins PASS local, parser e Win32 real pendentes de autorização de única rodada. Nenhuma mudança no seletor/actor anterior ou produto.
