# Parecer V4 aceito — investigação offline e plano Invoke (30/12/2026 BRT)

Parecer do idealizador: diagnóstico V4 ACEITO, Lote 5 NÃO HOMOLOGADO. Run 52878052051, job 163699682277, attempt 1, commit de execução 0122e35238a9d7cb3efcc7da78de6d8797cc5801, commit custódia 56b02d871f28d48ef218087737642591f82f5846, recibo SHA-256 67e15b9fcc2e68049e5657d30e0a1fc57556afb91aaf6886dbaf097ba4d2a65e. Investigação exclusivamente offline dos 591 registros e log existente: alvo File > Select Windows Image... (RuntimeId 42,66110,4,10598606), chamada síncrona STA `$p.Invoke()` linha 251 do ator fixado. Em 118,192 ms após início, main desabilitada, diálogo criado ainda invisível; 320,707 ms após início, diálogo único #32770 visível/habilitado; mapeamento após 322,420 ms, 21 filhos. Exceção 0x80131505 aos 62,954 s; diálogo persistiu pelo menos até última amostra 22:25:13,397 BRT (26,860 s após retorno por exceção). A causalidade interna/stack do provedor não foi coletada: sem evidência. O título e os textos do diálogo também não foram coletados por desenho V4: sem evidência. Classe/IDs compatíveis com seletor de arquivos, não prova texto, XML ou sucesso da seleção. Classificador IME corrigido, timeout não corrigido. Faturamento pós-run consultado autenticado: filtro exato repo:99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado, Actions Windows, 31/12 UTC (30/12 BRT), bruto US$0,03, desconto US$0,03, faturado US$0,00; única execução listada nesse dia UTC, relatório agregado por dia/repositório, não nota individual por run. Orçamento Actions US$0/US$0 Usage blocked. Nenhuma alteração de billing. Zero nova execução.

## Provas
- [Run](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/actions/runs/52878052051) e [recibo](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/blob/56b02d871f28d48ef218087737642591f82f5846/lot5/receipts/wsim-v4-52878052051-compact.jsonl); [ator fixado, linha 251](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-laboratorio-privado/blob/7bacdf5e55195527f0023528550cc2721de0342a/lot5/diagnose-wsim-invoke-phased-v3.ps1#L247-L261).
- [Faturamento pós-run](https://github.com/settings/billing/usage), filtro exato acima. [Orçamento](https://github.com/settings/billing/budgets).
- 591 registros: 452 eventos, 87 baseline_row, 30 row, 21 control, 1 control_status. 446 amostras; 1 baseline, 1 principal desabilitada sem nova janela visível, 444 diálogo válido. Todos os filhos PID 5980/TID 8768, raiz 66134, principal 393704, sessão 2. 17 visíveis, 20 habilitados; IDs não são nomes de controles e podem repetir em diferentes pais.

| HWND | Parent | Control ID | Classe | Visível | Habilitado |
|---:|---:|---:|---|---|---|
| 66136 | 66134 | 1091 | Static | sim | sim |
| 66138 | 66134 | 1137 | ComboBox | sim | sim |
| 66142 | 66134 | 1088 | Static | não | sim |
| 66144 | 66134 | 1184 | ToolbarWindow32 | sim | sim |
| 66146 | 66134 | 1120 | ListBox | não | sim |
| 66148 | 66134 | 1090 | Static | sim | sim |
| 66152 | 66134 | 1148 | ComboBoxEx32 | sim | sim |
| 66154 | 66152 | 1148 | ComboBox | sim | sim |
| 66158 | 66154 | 1148 | Edit | sim | sim |
| 66162 | 66134 | 1089 | Static | sim | sim |
| 66164 | 66134 | 1136 | ComboBox | sim | sim |
| 66168 | 66134 | 1040 | Button | não | não |
| 66170 | 66134 | 1 | Button | sim | sim |
| 66172 | 66134 | 2 | Button | sim | sim |
| 66174 | 66134 | 1038 | Button | sim | sim |
| 66176 | 66134 | 1088 | ToolbarWindow32 | sim | sim |
| 66178 | 66134 | -1 | ScrollBar | sim | sim |
| 66202 | 66134 | 1121 | SHELLDLL_DefView | sim | sim |
| 66204 | 66202 | 1 | SysListView32 | sim | sim |
| 66208 | 66204 | 0 | SysHeader32 | não | sim |
| 131696 | 66134 | 0 | #32770 | sim | sim |

## Plano Invoke MTA — submetido, NÃO AUTORIZADO

1. **Escopo/ambiente:** única intervenção no cliente de automação do laboratório privado, jamais no produto. Próxima implementação somente após autorização separada; primeiro candidato inerte e testes locais de sucesso, bloqueio, exceção, duplicidade, identidade divergente, timeout, estado parcial e limpeza; apresentar pins SHA-256/assinaturas e contagens fixas antes do despacho. Após autorização EXPRESSA de uma validação: manual, windows-2025 AMD64, MAIN do zeuvoryx-laboratorio-privado, job máximo 12 min; manter classificador V4, seletor e guardas provados. WSIM/ADK mesmos pins oficiais; instalar somente se ausente em runner descartável, uma vez, custo adicional zero confirmado novamente. Sem XML/ISO/VHDX/VM, boot, build, alteração de proteção, merge ou ação em branch congelada.
2. **Arquitetura:** supervisor independente, helper em processo próprio com uma thread dedicada que não possui janela, COM MTA explícito antes de criar UIA. Recriar e revalidar alvo, parent, PID/TID/sessão/RuntimeId, padrão Invoke e baseline nessa MESMA thread; não transportar objeto/pattern STA entre apartments. Um único Invoke com relógio monotônico; sinalização de início, retorno/exceção e heartbeat do supervisor, observador Win32 V4 independente. Referências: [Microsoft InvokePattern](https://learn.microsoft.com/en-us/dotnet/api/system.windows.automation.invokepattern.invoke?view=netframework-4.8.1), [UIA threading / MTA](https://learn.microsoft.com/windows/win32/winauto/uiauto-threading). Microsoft admite bloqueio dependente do provedor, especialmente modal; MTA não garante retorno nem cancela COM. Hipótese interna não demonstrada. 
3. **Timeout próprio:** proposto 15 s a partir do início do Invoke (V4 diálogo em 0,321 s, timeout do provedor ~63 s); supervisor nunca espera indefinidamente nem declara tarefa cancelada se só expirou espera. Ao expirar, coletar dump de estado read-only por no máximo 10 s: timestamps monotônicos, PID/TID/apartment, stack/estado de espera se acessível, HWND/owner/visibilidade/habilitação, estado dos 21 controles e HRESULT se disponível; resultado do dump, limites e SHA-256. Preferir diagnóstico de estado/thread sem dump de memória completa ou conteúdo sensível. Se stack indisponível, declarar sem evidência e não inferir causa. Só consultar título/legendas de raiz e Static/Button do diálogo confirmado, com chamadas de leitura limitadas (WM_GETTEXT via SendMessageTimeout, 200 ms por chamada e limite total de 5 s), sem ler conteúdo de Edit, sem entrada/click/Cancel ou seleção de arquivo. Registrar texto literal somente se realmente retornado, truncamento/erro explícito. Após preservar recibo, encerrar somente processos descartáveis próprios, com identidade conferida, sem Thread.Abort, sem matar serviço do Windows; confirmar saída e limpeza. Zero novo Invoke.
4. **Critério prévio:** PASS de correção do Invoke apenas retorno normal comprovado em até 15 s, sem HRESULT/timeout, único alvo, diálogo modal único e recibo terminal íntegro, preservação V4 e limpeza. Se modal continuar aberta e helper estiver bloqueado ao vencer deadline, REPROVADO para correção, mesmo que supervisor funcione e obtenha dump útil: hipótese de modalidade continua, não homologar. Erro, texto/identidade inconclusivos, dump obrigatório incompleto quando timeout, recibo divergente ou qualquer pré-gate falho também reprova/interrompe. Não alterar critério depois. Se a evidência apontar bloqueio por diálogo pendente, eventual experimento de Cancel nativo exige autorização distinta e critérios próprios; não nesta rodada.
5. **Tempo/provas:** V4 medido 2min53s total; estimativa 3–5 min da futura rodada com margem para coleta/limpeza, não promessa. Recibo inicial e terminal com run_id, job_id, attempt, commit de código e workflow, SHA-256 de cada evidência e pins, estado MTA, identidade, retorno/HRESULT, tempo próprio, dump/limites, captura literal quando disponível, faturamento pós-run. Sem artefato Actions adicional; custódia no Git privado, índice na branch documental. Reportar uma única vez; reprovação: parar/preservar/registrar, sem retry.
6. **Limite:** não há autorização para implementar/ativar/disparar agora. Não confundir diagnóstico de Invoke com aprovação de XML, boot restaurado ou homologação cumulativa. Lote 5 pendente, Lote 6 bloqueado, EXE final bloqueado. Ruleset 30920734 e quatro HEADs preservados.
