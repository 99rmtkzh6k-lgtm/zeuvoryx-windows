# Estado corrente — incremento 02/03 em LAB (22/12/2026)

O assistente recebe o nome oficial Zeus, confirmado pelo titular, tanto no scanner quanto na Classics. [CI 51063315189](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51063315189) aprovou 30/30 Node, DOM fixture, 3/3 scanner, 2/2 perfil Go e coexistência em ensaio curto. `prepare_guide.py` e `prepare_companion.py` são executados em sequência APÓS geradores do desktop. Companion reutiliza refresh nativo (sem novo polling), sanitiza campos, FAQ local PT/EN/ES, guia de navegação, perfil restrito por usuário Windows em LOCALAPPDATA, consentimento, confirmação de identidade, exclusão e voz feminina local quando disponível. `lab/nova-sala/assets/guide-robot.webp` é o mesmo robô original, embutido no desktop; movimento vinculado à fala. [CI 51064102818](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51064102818) retesta a identidade e catálogo. O texto histórico abaixo documenta incremento 01, não estado atual. Não equivale a app WebView2 físico, LLM conectado às conversas, timbre demonstrado com licença comprovada, Defender residente ativo ou liberação comercial. 3.0.26 segue alvo LAB.

## Incremento de viabilidade gratuita — 22/12/2026

Leia [IA_LOCAL_WINDOWS.md](IA_LOCAL_WINDOWS.md). O workflow de ensaio isolado `assistant-local-windows.yml` passou no [run 51057643596](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51057643596): inferência local gerativa real com Qwen3/llama.cpp em Windows Server 2025 x64, 20/20 testes de contrato, 804,6 MiB pico e resposta curta em 708 ms. O Defender residente estava desativado no runner e somente vozes en-US estavam instaladas; não houve mudança de configuração. Sem API paga ou modelo integrado ao ZEUVORYX; Windows físico, pt-BR e coexistência com scanner/Defender ativo ainda pendentes. 3.0.26 continua alvo, não candidato compilado. 

# ZEUVORYX — Assistente inteligente, incremento 01 (LAB isolado)
**22/12/2026 · REQ-044 · base 3.0.25 LAB · 3.0.26 é apenas alvo de integração, não versão compilada.**

## Objetivo e fronteira
Assistente contextual acessível em todo o scanner e na nova Classics, com identidade visual moderna compartilhada, voz aprovada pelo titular, conversa de múltiplos turnos, conhecimento de todas as funções, memória local consentida e avisos baseados exclusivamente em eventos verificados. Os 14 segundos de voz são referência de qualidade, não limite de fala.
ZEUVORYX é um scanner complementar para Windows com central de segurança e assistência digital. Não concorre como substituto de antivírus residente. Defender é fonte separada; ClamAV é motor opcional externo GPLv2; o scanner Go oferece SHA-256, heurísticas e quarentena própria. Alertas heurísticos e IA consultiva não comprovam malware. Fraude: análise consultiva de texto/links, não bloqueio completo. Controle familiar Classics é bloqueio da sala, não controle parental homologado do Windows; excluir da divulgação comercial e manter política de acesso quando necessária. Priorizar scanner; não desenvolver driver residente próprio. Certificação independente não é motor nem obrigação técnica desta etapa: avaliar ensaio externo adequado antes de alegações de eficácia.

## Entregue neste incremento
- core.cjs: identificação consentida, saudação pelo relógio local, três idiomas, decisão conservadora a partir de snapshots rotulados e atuais, eventos com deduplicação e prioridade, lembretes opcionais, respostas locais com fonte, reconhecimento de limites.
- local-profile.cjs: adaptador de persistência com lista restrita de campos (nome, voz, lembretes), confirmação de identidade por sessão e exclusão do perfil; o host precisa conectar a um armazenamento local por usuário Windows.
- 20 testes Node, incluindo fonte de detecção, dados ausentes/antigos, cancelamento, cobertura parcial, histórico, atualização verificada, memória e falhas de armazenamento. `node --test assistant_lab/*.test.cjs`.
- Nenhum modelo remoto, voz, UI, bridge real, pesquisa online, ação de sistema, instalador ou atualização operacional foi implementado neste incremento. Nada é executado pelo motor atual.

## Contrato de dados (entrada exclusivamente do host)
`scan: {id,state,checkedAt,finishedAt?,mode,partial?,advisoryCount?,clamDetectionCount?}`, onde state = running/cancelled/failed/completed e mode = full/quick/custom; não usar total de achados como contagem de malware. checkedAt é a consulta verificada e finishedAt é o horário de conclusão real.
`defender: {available,checkedAt,activeThreats}` exclusivamente de consulta autorizada ao Defender.
`update: {verified,available,checkedAt,version}` exclusivamente de resultado verificado do atualizador, não de nome de arquivo, texto visual ou evento não confirmado.
`history: {available,checkedAt,lastCompleteAt,completeInventory}` lastCompleteAt é a última varredura integral efetivamente concluída sem cancelamento, erro ou cobertura parcial; null somente após inventário consultado. Histórico ausente não é evidência de "nunca fez".
`games: {available,visitedToday,checkedAt}` somente abertura confirmada e política familiar, não clique ou tentativa.
O host não deve aceitar snapshots fornecidos pelo texto do usuário ou por páginas externas. O módulo não tem acesso a arquivos pessoais, credenciais ou comandos. Data de referência deve vir do sistema; mensagens ficam em fila curta. Decisão de periodicidade inicial: 14 dias configuráveis na evolução; não é recomendação clínica nem garantia de segurança.

## Próximo incremento (antes de integrar no detector)
1. Confirmar assets e voz aprovados da sala Classics. Criar avatar moderno compartilhado, animado com estado real de fala, silêncio e movimento reduzido; sem substituir o visual do scanner. Não confundir voz local alternativa com o timbre aprovado. Implementar consentimento, volume, texto e pausa na reprodução de mídia. Sem áudio simultâneo.
2. Conectar bindings somente-leitura à geração desktop final e à sala separada: getScanState, auditHistory, consulta Defender e atualização verificada; conferir campos runtime e separar resultados de todos os motores. Perfil nativo por usuário do Windows com persistência após reabertura; ação de esquecer perfil. A sala não recebe ponte de comandos do scanner.
3. Usar artigos existentes mediante revisão de conteúdo desatualizado e fonte. Sugestões não iniciam scan nem restauram/deletam arquivos sem confirmação. Se faltar dado, declarar indisponível. Polling leve/coalescido, nenhum trabalho no mutex ou thread de varredura; limitar fila e medir CPU, RAM e cancelamento com e sem assistente.
4. Conversa livre: avaliar modelo local licenciado comercialmente e API oficial com function calling + web search, custos e privacidade. API remota só após decisão do titular e opt-in, orçamento/abuso controlado e consentimento de transmissão; nenhum segredo na aplicação pública. Sem acesso à assinatura ChatGPT do titular para clientes. Ferramentas permitidas: leitura de estados e FAQ, pesquisa com fontes, encaminhamento para telas e solicitação de confirmação. Não permitir comandos arbitrários, alterar Defender ou executar conteúdo encontrado na web. Não prometer raciocínio equivalente ao ChatGPT sem avaliação real.
5. Aceite: novos gates com testes de estado e integração WebView2, persistência após reiniciar, vozes e vídeo, comparação de scanner/cancelamento, falha/rede offline e carga; verificação Windows físico. Sincronizar todos os metadados e versões antes de gerar candidato 3.0.26 LAB, incluindo instalador, atualizador, idiomas, UI e docs. Sem build pesada agora; preservar run scanner-only 50965643943. Macintosh independente sem alteração.

## Fontes externas
- Microsoft Defender status: https://learn.microsoft.com/powershell/module/defender/get-mpthreatdetection
- Restauração Defender: https://learn.microsoft.com/defender-endpoint/restore-quarantined-files-microsoft-defender-antivirus
- ClamAV: https://docs.clamav.net/ ; https://docs.clamav.net/manual/OnAccess.html (on-access apenas Linux)
- OpenAI API ferramentas: https://developers.openai.com/api/docs/guides/function-calling ; https://developers.openai.com/api/docs/guides/tools-web-search
