# 26/12/2026 — ZEUVORYX SHIELD 3.0.27 LAB — AS-00
- Identidade do EXE aprovada em [51942823151 SUCCESS 21/21](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51942823151); versão/fabricante e ícones 7/7 comprovados, regressão verde. Novo artefato 17910536079. Próximo: composição/instalador integral. Nenhuma publicação.

- Conversa local limitada pela ponte nativa e WebView2 real: [run 51892640162](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51892640162), SUCCESS, 17/17 etapas, 78/78 JavaScript, modelo Qwen 0,5B, geração rotulada não verificada.
- Adicionado bloco isolado de instalação offline do runtime (não do produto completo): scripts de pacote, verificação de hashes, Inno Setup LAB separado, prova Windows com conta realmente padrão vinculada ao SID, desinstalação pelo uninstaller próprio. Testes locais Python 3/3 e YAML válido; Windows CI [51893987701](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51893987701) comprovou instalação, execução padrão e desinstalação. Licenças coletadas com os bytes de origem, revisão completa pendente.
- Não altera scanner, mídia, Classics, voz, galeria, arquivos originais, launcher já provado ou instalador histórico. Sem distribuição e sem atualização automática. AS-00 aberta; AS-01 não iniciada.

- Novo gate de teste LAB: identidade do instalador, cancelamento nativo após o processo real estar pronto, liberação de job/lease/porta e suporte offline pós-desinstalação. Run 51938880681 interrompida na identidade do instalador; os cenários de cancelamento e fallback não foram executados. Run 51938880732 PASS (16/16). Novo diagnóstico registra os valores reais antes da instalação e conserva o critério estrito; novo resultado pendente. Não é prova do instalador completo nem cancelamento real na UI.

- Causa comprovada no run 51939592324: 42 espaços ASCII à direita de CompanyName; versão correta. Correção estrita de preenchimento com 19 casos adversariais antes do build; confirmação Windows pendente.

- Run 51940410481 SUCCESS 15/15; identidade e política 19/19, cancelamento nativo do runtime instalado e fallback pós-uninstall aprovados. Run 51940410455 SUCCESS 17/17 e 78/78 JS. AS-00 ainda aberta: instalador integral e prova UI instalada pendentes.
- AS-00: prova de composição offline integral em CI (EXE, Classics, assinaturas locais e runtime); identidade PE observada separadamente, sem instalação ou publicação. Composição real: [51941574707 SUCCESS](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/51941574707), 489 arquivos/722354636 bytes, regressão 51941574655 SUCCESS. EXE 0.0.0.0, sem fabricante e ícones; identidade não aprovada. Instalador integral ainda não gerado. Evidência docs/LAB327-AS00-product-composition-passed.json.

## Histórico preservado

## 3.0.23 LAB — recuperação de cobertura histórica (26/11/2026)

3.0.22 build 36: CI 65/65, candidato não homologado fisicamente. 3.0.23: reconhecimento de ZIP pelo conteúdo e importação validada de IOC; build 37 em validação. Não instalar como proteção principal. Consulte o memorando.

## 3.0.22 LAB — realinhamento P0, não homologado

Base 3.0.21 build 34 preservada. Correções de cobertura e gráfico no código, build 35 falhou na configuração, sucessor edf5c84 em validação sem aprovação confirmada. Não instalar. Consulte o memorando.

## 3.0.21 LAB — recuperação incremental (26/11/2026)

Candidato em preparação/CI ainda não confirmado, baseado na 3.0.20 build 32. Dez jogos retrô independentes licenciados MIT importados, catálogo parental sincronizado, retentativas limitadas de bloqueios Windows 33, recuperação do monitor de alterações e diagnóstico ClamAV de códigos completos. [Auditoria de campo 3.0.21](AUDITORIA_CAMPO_321.md). O último instalador confirmado antes desta revisão continua sendo o [3.0.20 build 32](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45893446138/artifacts/15153411964). Não divulgar a 3.0.21 como aprovada antes do CI, hashes e teste físico. Proteção residente, cobertura integral e causas individuais ainda pendentes. Sem ROMs proprietárias ou alteração de Defender.

## 3.0.19 LAB — integração dos 32 artigos e validação do candidato

Hash e identidade na quarentena, término e resumo nativo do ClamAV no JSON, e 2048 MIT no lugar do Arcade antigo. [CI e testes](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45883312622).

## 3.0.18 LAB — Central de Segurança do Windows

Ações diretas do Defender com confirmação, reconsulta, auditoria seletiva e diagnóstico de serviços, coexistência e políticas. Indicadores corrigidos. [Testes](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45853385995/artifacts/15133844653).

## 3.0.17 LAB — integração complementar verificada (26/11/2026)

Consulta Windows mantida durante a finalização dos motores. O diagnóstico ClamAV separa mensagens, motivos de limite e contagens nativas. FreshClam explicita a validação de carga da base. O ZIP inclui manifesto do build. [CI validado](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45850320492).

## 3.0.17 LAB — integração complementar Windows

A mesma branch LAB reúne os ajustes na consulta de segurança do Windows, no diagnóstico do ClamAV e no manifesto de compilação. A evidência funcional EICAR da [Issue #5](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/issues/5) integra a [auditoria complementar](AUDITORIA_MOTORES_2026-11-26.md). A validação experimental está vinculada ao [CI 45850320492](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45850320492).

## ZEUVORYX 3.0.16 LAB — integração P0 (26/11/2026)

Candidato experimental Windows x64 na branch `lab-integracao-p0-20261126`, baseado no pipeline 3.0.15 do commit `b90fa60`. Após o cancelamento da etapa ClamAV, a consolidação aguarda até dez segundos pela evidência final do motor. Se o motor não retornar, o relatório registra cobertura parcial e encerramento do motor sem confirmação. Resultados tardios não entram em outra sessão. O prazo operacional por modalidade permanece igual ao da base. CI Windows e Ubuntu aprovado. Instalação, migração e testes ClamAV passaram no runner. Validação física das varreduras completa e rápida ainda pendente.

## Determinação vigente do idealizador — 25/11/2026: Artigo 37 substituído

Não há limite interno obrigatório de tamanho para o ZEUVORYX: revogados o teto de 200 MB e a meta numérica de 150 MB. O instalador, ZIP, motores, bases e dependências poderão crescer quando tecnicamente necessários. Priorizar proteção, eficácia, estabilidade e desempenho; continuar medindo e otimizando tamanho, RAM, CPU, disco e downloads sem remover cobertura ou funcionalidades aprovadas apenas para reduzir bytes. Registrar crescimento e justificativa, respeitar limites externos dos canais de distribuição e manter controles de integridade, licenças, gratuidade e validação. Registros anteriores de limites são históricos. Entregar sempre que possível o ZIP completo no ChatGPT para compartilhar pelo WhatsApp, não somente o link GitHub.

# ZEUVORYX Antivirus 3.0.15 LAB — Olympus | Referência vigente 25/11/2026

**CI aprovada; candidato Windows x64 para teste físico controlado. Não é versão comercial.**

- Código efetivamente compilado: [c8bf1fd](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/commit/c8bf1fd7614e44de297569663fc90fa5ab066a47), ramificação [Olympus P0](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/tree/lab-olympus-p0-defender-20261125).
- [CI integral](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45675394546): 48/48 etapas Windows concluídas com sucesso, cinco ciclos de regressão de módulos Windows e Linux, dez ciclos gerais e cinco testes do aplicativo instalado no CI. Migração 3.0.6 → 3.0.15 testada no CI.
- [ZIP do instalador LAB](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45675394546/artifacts/15052358598): 192807638 bytes (192,81 MB decimais), abaixo do teto histórico de 200 MB (revogado); SHA-256 do ZIP informado pelo GitHub: bd9bcd3461e7189944a9a295b5a5e4e1fff447652c798d87e00aa24b4ca56744. Não é o hash individual do EXE; não houve verificação independente dos bytes nesta consulta. O portátil (295087036 bytes) é um pacote separado de teste; a entrega recomendada continua sendo o instalador completo.
- Revisão incremental: três commits desde 935b906, três arquivos alterados; distinção entre comando Defender aceito e eventos de varredura observados (1000/1001/1002), teste de contrato, workflow isolado e auditoria. Vínculo exclusivo dos eventos, execução PowerShell real e exportação integrada da evidência ainda não comprovados.
- Preservar interface, autoria Leonardo A. Botelho, identidade Olympus e requisitos REQ-001–043. Nenhuma promoção de código para main; main permanece referência histórica com documentação atualizada. Manter proteções Windows ativas.
- P0 pendentes: teste físico rápido/completo, RAM 2/4/8/16 GiB, progresso/ETA, copiar JSON e recuperação, cobertura dos motores, Defender por sessão e eficácia independente. CI não comprova proteção integral. Sem publicação comercial, atualização automática de produção ou cobrança.
- About público consultado: já informa 3.0.15 LAB e validação física em andamento; homepage correta; Topics vazio. O conector não expõe escrita administrativa desses campos. Sugestões de tópicos: antivirus, windows, golang, cybersecurity, endpoint-security, clamav, threat-detection.

## Registros históricos — preservar para auditoria

## Execução do protocolo mestre — 25/11/2026
Base comprovada: 5b3dcaecdb895c803ee063eeb069674b7c477506, CI 45667658632 48/48 etapas, artefato 15049366588 (192812087 bytes); testes de módulos Windows/Linux 45667658710. Revisão de código encontrou exposição de arquivo .json durante gravação e disputa entre geração de texto e exportação manual. Corrigido: publicação por rename após sync/close de .json.tmp, exclusão mútua dos comandos da interface, teste de não exposição durante gravação e teste do handler JS gerado em cinco ciclos de cópia normal e fallback. Teste JS usa DOM simulado; não comprova clipboard do Windows físico. Nova compilação desta revisão ainda não aprovada. Não promover main ou publicar comercialmente. Prioridades pendentes: validação física 2/4/8/16 GiB, confirmação Defender por sessão, motor leve de assinaturas, cobertura real, auditoria de licenças e segurança. About atual indica LAB; Topics ainda vazio, conector sem operação administrativa de edição.

## P0 — relatório copiável no próprio ZEUVORYX (25/11/2026)
Requisito físico do titular: clicar no programa, abrir campo com JSON selecionável e copiar/colar diretamente no ChatGPT ou WhatsApp, sem procurar pasta. Candidato lab-report-copy-20261125: atalho na tela principal para relatório atual, botão Exibir relatório JSON para copiar na central, caixa somente leitura, seleção integral e cópia explícita (fallback Ctrl+C). Atual/histórico/diagnóstico exibidos por ponte nativa sem exigir salvamento adicional; FieldLearn usa exportação local verificada antes da leitura. Limite de apresentação 2 MiB para não sobrecarregar máquinas pequenas; acima disso usar arquivo integral, nunca truncar JSON. Preservar exportação e recuperação automática; revisar dados locais antes de compartilhar, nenhum envio automático. Testes de formatação JSON, UTF-8, rejeição de dados inválidos e excessivos; CI e teste físico da navegação/cópia pendentes. Compilação adaptativa anterior permanece separada.

## P0 — perfil automático de recursos por computador (25/11/2026)
Requisito do titular: o software mede a máquina e adapta-se automaticamente a 2, 4, 8 e 16 GiB e aos processadores lógicos, sem configuração manual. Candidato isolado lab-adaptive-resources-20261125: política de 1–4 trabalhadores (limite de CPUs, RAM física, RAM disponível), aplicada ao scanner gerado de raízes e ao personalizado; medição via GlobalMemoryStatusEx a cada início de pool; RAM desconhecida ou <512 MiB disponível usa 1; 4 GiB usa até 2; 8 GiB até 3; 16 GiB até 4. Motores pesados serializados quando recursos limitados. Abaixo de 3 GiB físicos, ClamAV padrão explicitamente indisponível e cobertura parcial; scanner próprio não bloqueado e Defender não alterado. Isso não equivale a proteção igual em todos os perfis: meta de motor leve independente e validação em máquinas reais 2/4/8/16 GiB ainda pendentes. Limiares experimentais, não garantia de RAM máxima nem desempenho. Testes de decisão em Windows/Linux, CI integral e testes físicos exigidos. Preservar CI anterior e não promover main.

## Regressão prioritária — comparação 3.0.14 → 3.0.15 (25/11/2026)
Base a4603eb (CI 45617532781), candidato anterior 523eaa3 e revisão f9bf2d8: 88 caminhos diferentes entre base e revisão (82 entre base e primeiro candidato FieldLearn). Não atribuir a regressão a uma única causa sem teste físico. ClamAV recomenda 3 GiB RAM Windows sem outras aplicações; clamscan recarrega base em cada execução (https://docs.clamav.net/ e https://docs.clamav.net/manual/Usage/Scanning.html). PC físico ~4 GiB com 82–93% RAM, scanner próprio encerrado e espera ClamAV. Candidato isolado lab-regression-recovery-20261125: modo serial quando RAM total <= 6 GiB ou disponível < 3 GiB ou medição inválida, scanner próprio/inventário e consultas auxiliares antes do ClamAV; orçamento de 5 min começa na fase de assinaturas, não na espera; aquisição da exclusão mútua FreshClam respeita contexto de cancelamento. Não desabilita Defender nem reduz assinaturas. Limiares experimentais; avaliar impacto e cobertura. Teste de política em Windows/Linux. CI anterior 45665903752 preservado em outra ramificação; nova CI separada. Pendente: teste instalado de UI e ciclo completo em Windows físico 4 GiB, rastreamento Defender por sessão (https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-mdav-scan-issues), avaliação de desempenho seguindo https://av-comparatives.org/performance-test-methodology/; não houve acesso a fontes proprietárias. Não liberar produção. 

## Evidência física — integração Microsoft Defender (25/11/2026)
Vídeo de 32 segundos: Central de segurança exibe um alerta geral e mensagem 'Comando de varredura rápida concluído. Consulte o histórico de proteção.'; usuário confirma nova verificação rápida Defender. Não é possível comprovar no vídeo conclusão efetiva, contagem ou ameaça atribuída ao Defender. Código gerado windows-build.yml retorna mensagem fixa após Start-MpScan sem correlacionar início/fim com eventos. P0: diferenciar solicitação, execução, conclusão confirmada, cancelamento e indisponibilidade; obter estado e horários Get-MpComputerStatus e correlacionar eventos Defender Operational 1000/1001/1002 com sessão; separar alertas de cada motor e contagens desconhecidas; incorporar evidência ao JSON local. Não inferir ameaça ou segurança, não alterar políticas do Windows. Esta revisão é registro documental, não implementação desse novo requisito. CI da recuperação automática 45665903752 em andamento na consulta; não interromper.

## Revisão P0 — recuperação automática e tempo da varredura rápida (25/11/2026)
Implementação candidata: snapshot JSON local no início e a cada 30 segundos, relatório final inclusive cancelamento, sem depender da navegação e sem envio automático. Arquivos únicos, último parcial preservado se falhar o final, falhas de gravação registradas; abrir pasta explicitamente no Explorer. Não alterar seleção de transferência manual. ClamAV: status de preparação e análise distintos, timeout de 5 minutos apenas no modo rápido (marcar cobertura parcial, nunca sucesso), espera de subprocessos limitada após cancelamento. O limite é decisão inicial de laboratório, não medição física; pode exigir análise completa, especialmente na primeira atualização. Preservar Defender e assinaturas, não ocultar limites. CI nova pendente e causa integral da falha física não comprovada. Testar recuperação, navegação, cancelamento, consumo e relatório em máquina real.

## P0 — Vídeo: Central de relatórios inacessível e limites ClamAV (25/11/2026)
Vídeo físico mostra Relatórios no menu e área central sem conteúdo de exportação após seleção. Causa estrutural encontrada: prepare_reports315.py adicionava nav e section, mas a lista explícita de destinos da UI não incluía reports315. Revisão candidata registra reports315, retira diagnostics da lista de seções principais (agora aninhada), exige âncora única e verifica registro na geração. Validar no Windows: clicar Relatórios, selecionar atual/histórico/diagnóstico/FieldLearn, gerar JSON, verificar pasta %USERPROFILE%\\ZEUVORYX-Relatorios e transferir por escolha explícita. No vídeo também aparecem Heuristics.Limits.Exceeded.MaxFileSize em arquivos ZIP/EXE; não é malware confirmado; apresentar limites separadamente dos alertas do scanner, investigar cobertura e desempenho com RAM baixa. A correção atual é de navegação, não altera o motor ClamAV nem resolve todos os limites. CI desta revisão pendente; revisão anterior ad42721 aprovada 48/48.

## Evidência de vídeo e CI corretiva — 25/11/2026
Vídeo do PC físico: scanner próprio encerrado, aguardando ClamAV e consolidação; 202/209 arquivos, 770,1/770,5 MB, saldo exibido 371,8 KB e 7 arquivos, 0 B/s, 0 alertas exibidos. CPU/RAM elevadas nas amostras (RAM total 3,9 GiB). Não confirma deadlock nem cobertura total. Prioridade P0: medir preparação das assinaturas, execução ClamAV, consolidação e consultas auxiliares separadamente; registrar tempo, heartbeat e cancelamento; distinguir ausência de progresso próprio de falha do motor de assinaturas; investigar consumo e evitar processos concorrentes desnecessários em PC de 4 GiB. CI corretiva do inventário ad42721 aprovada 48/48 no run 45661075658, módulos run 45661075714 aprovados. Artefato LAB 15047060195, 192799452 bytes. Ainda requer teste físico; esta revisão não comprova resolução da espera pelo ClamAV. Sem promoção pública.

## Atualização de campo — 25/11/2026 · 3.0.15 LAB
A primeira compilação FieldLearn (523eaa3) foi aprovada no CI, mas o teste físico relatou interrupção da varredura rápida. A revisão corretiva [ad42721](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/commit/ad42721210a22afda99796d54a91eeb540fe6aed) inicia inventário e análise em paralelo e evita manter métricas antigas após falhas de medição. [Testes dos módulos aprovados](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45661075714); [compilação integral em andamento na última consulta](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45661075658), sem novo instalador liberado. A capacidade C: foi confirmada pelo Windows: 222,94 GiB, dos quais 63,37 ocupados e 159,57 livres; não confundir capacidade, espaço ocupado e escopo elegível. Causa do travamento ainda não comprovada. Sem produção, sem promoção pública e sem alterações no código de main. 

### Pendências secundárias — Olympus Arcade
Feedback do titular: refazer jogo da velha em grade 3×3 clássica; memória com cartas e pares reconhecíveis; maior/menor com baralho padrão; paciência clássica com pilhas e cartas coerentes; dominó com peças e pontos tradicionais. Preservar xadrez e Blocos do Olimpo, com polimento eventual. Usar implementação própria e recursos de licença compatível, sem copiar conteúdo proprietário. Prioridade absoluta: proteção, estabilidade, varredura e relatório. Nenhuma implementação dos jogos foi realizada nesta atualização documental.

### Metadados administrativos
About ainda em 3.0.13 LAB e Topics vazios na consulta. O conector atual não expõe escrita administrativa desses campos; pendência explícita, sem alegar atualização. Homepage permanece correta. Texto recomendado: ZEUVORYX Antivirus 3.0.15 LAB | Windows x64 | ClamAV, FieldLearn and scan diagnostics | Laboratory candidate; physical validation ongoing.

## 25/11/2026 — Falha física: varredura aparentemente não iniciou (revisão candidata)
Relato em outro PC após instalação: programa/varredura não rodou, causa física ainda não confirmada. Run 45655618261 aprovou 48/48 no commit 523eaa3; nomes GitHub não explicam diretamente execução local. Encontrado bloqueio estrutural real: concurrent314 fazia inventário completo de forma síncrona antes de iniciar scanner/assinaturas. Correção candidata: inventário em goroutine cancelável, publicação incremental, cancelamento quando scanner termina, preservação de estado parcial/cancelado; leitura do disco em paralelo pode aumentar I/O e requer teste físico. Painel identifica capacidade dos volumes letra fixa e espaço disponível ao usuário (não capacidade física SSD); mostra bytes/API no tooltip e limpa valores antigos em falha da medição. Nenhum valor 222 fixo identificado nesse caminho. Sem confirmação de causa do relato ou de correção integral; testar inicialização, inventário/scan simultâneos, cancelamento, relatório e comparação de unidades. Preservar commit anterior aprovado e main sem alterações de código. CI pendente; sem novo download aprovado.

# Estado atual — ZEUVORYX 3.0.15 LAB · FieldLearn (25/11/2026)

**CI aprovada; candidato de laboratório para teste físico, não versão de produção.** Código validado: [523eaa3](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/commit/523eaa35a4c0b9eac1de75b460c7fb7aa6574b89). [Compilação Windows: 48/48 etapas](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45655618261) e [testes dos módulos Windows/Linux](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45655618172), ambos concluídos com sucesso no mesmo commit. Instalador, migração 3.0.6 → 3.0.15 e cinco testes instalados aprovados no CI. [Instalador completo LAB Windows x64](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45655618261/artifacts/15044435988) (ZIP 192.799.982 bytes; requer acesso ao GitHub). [Código candidato](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/tree/523eaa35a4c0b9eac1de75b460c7fb7aa6574b89) · [Auditoria](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/blob/lab-fieldlearn-20261125/AUDITORIA_CAMPO_2026-11-25.md) · [Protocolo comparativo](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/blob/lab-fieldlearn-20261125/lab/COMPARATIVE_PROTOCOL_2026-11-25.md).

FieldLearn registra observações agregadas do scanner ZEUVORYX, ClamAV e eventos operacionais Defender para exportação JSON voluntária. Não equivale a treinamento autônomo, comparação arquivo a arquivo ou prova de eficácia real. IA experimental avaliada em cenários sintéticos, não malware real. AMSI operacional, proteção residente integral, desempenho e coleta em PC físico e eficácia independente permanecem não comprovados. Manter as proteções do Windows; não promover a release pública nem alterar o código de produção antes da aprovação física. Esta atualização é exclusivamente documental; a aprovação refere-se ao commit acima.

## Histórico de desenvolvimento (registros anteriores)

> **3.0.15 LAB — cinco revisões próprias:** decodificação UTF-16 com menos alocações intermediárias; limite de todos os eventos Sysmon; recuperação do monitor e contador saturado; distinção de resumo e cobertura conhecida; inventário com aritmética verificada. Commit cab3ab1b7c930eb487ab2ff8d0b2efec976df86b. Cinco ciclos de testes em Linux/Windows e benchmark configurados; resultados pendentes. Sem aprovação de produção.

> **3.0.15 LAB — aperfeiçoamento próprio:** ScriptGuard UTF-8/16/32 com BOM e limites; BehaviorWatch com limite XML e deduplicação de persistência; ChangeGuard com timestamps monotônicos; contabilidade explicita quando o número de erros é desconhecido. Testes acrescentados, validação CI pendente; não equivale a novos motores completos nem a eficácia comprovada.

> **3.0.15 LAB — motores independentes:** teste operacional AMSI separado por tag `amsi_integration`, executado em workflow próprio a cada revisão candidata; falha de provedor permanece reprovação da validação AMSI, nunca sucesso. Compilação LAB do scanner próprio e ClamAV independente, sem aprovação pública ou física. [Mini memorando](AUDITORIA_CAMPO_2026-11-25.md).

> **3.0.15 LAB — proteção nativa candidata:** cliente AMSI em Go e testes adicionados; compilação cruzada Windows x64 aprovada para o módulo isolado, não execução Windows. Integração com scanner, CI e teste físico pendentes. Sem promoção de versão pública. [Mini memorando](AUDITORIA_CAMPO_2026-11-25.md).

> **25/11/2026 — ZEUVORYX 3.0.15 LAB (candidato em desenvolvimento):** interface e recursos atuais preservados; ClamAV em lote único, correções de cobertura/ETA, alertas e JSON com diagnóstico Windows/Sysmon. Identidade 3.0.15 preparada para compilação. CI, teste físico e eficácia independente pendentes; não é versão de produção nem contém SDKs comerciais. [Código candidato](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/tree/windows-3.0.14-audit-fix) · [Memorando](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/blob/windows-3.0.14-audit-fix/AUDITORIA_CAMPO_2026-11-25.md).

> **25/11/2026 — 3.0.14 LAB, revisão de auditoria física (candidata):** correções de ETA global, inventário parcial, publicação incremental ClamAV, JSON e alertas por categoria. Novo teste de regressão; compilação e validação física pendentes. Proteção residente, navegação, memória, antirransomware e eficácia independente ainda não comprovados. Avaliar SDKs OEM oficiais sem contratar ou distribuir sem licença. [Auditoria e mini memorando](AUDITORIA_CAMPO_2026-11-25.md).

> **3.0.14 LAB · Correção do teste instalado:** CI 45614993623 aprovou motores independentes, compilação e cinco ciclos de instalação/migração; falhou ao localizar amostra benigna. Preparação literal e individual, verificação de existência/tamanho e diagnóstico adicional antes/depois FreshClam, preservando critérios e proteção Windows. Nova CI pendente, sem liberação. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB — pacote unificado:** Controle parental independente no menu lateral, filtro DNS configurável no Windows, revisão de jogos real e painel de progresso durante jogos; correção de integração DROP/Go formatado; cinco ciclos de regressão e validação de instalação exigidos. CI e teste físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB · Central familiar do computador:** além do catálogo, integração de configuração voluntária de DNS familiar Windows, teste de bloqueio real IPv4, Microsoft Family Safety por conta e orientações de limitações. Sem alteração automática de rede nem garantia universal. CI e teste físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB · Proteção familiar:** revisão real de amostra HTML dos jogos e filtro opcional de catálogo por idade e categorias, senha local, avaliação do responsável e integração de acesso ao Microsoft Family Safety. Bloqueio de arquivos pornográficos e filtro global ainda pendentes. CI e teste físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB · Revisão real dos jogos:** busca HTTPS restrita, amostra HTML analisada por ClamAV e scanner local, consulta DROP disponível, resultado/hora/hash, abertura condicionada à revisão de cinco minutos. Sem garantia de conteúdo externo futuro. Validação CI e física pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB · Olympus Arcade:** Retro Game Arena com arte Zeus aprovada, colunas gregas, raios e cores fluorescentes, botões de relevo e identificação por plataforma. Sem nova dependência; funções e proteção preservadas. CI e teste visual pendentes.

> **3.0.14 LAB · Retro Game Arena:** módulo opcional de jogos gratuitos em páginas autorizadas/de autores, filtro por plataforma, busca, jogo local e arte vetorial; sem ROMs comerciais nem dependências novas. CI e teste físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **Correção de validação da arte 3.0.14 LAB:** CI anterior bloqueado por diferença de codificação JPEG. Comparação local confirmou a mesma arte de Zeus; agora são aceitos apenas os dois hashes verificados (original incorporada e cópia aprovada). CI pendente. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB Olympus Titanium — arte em tela inteira:** imagem original Zeus/Atenas preservada sem cortes, fundo fixo com preenchimento secundário, cartões translúcidos e texto sobreposto, opção de contemplação sem controles. CI e teste visual físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **Arte oficial Olympus Titanium 3.0.14 LAB:** imagem de Zeus/Atenas confirmada pelo proprietário; fundo e banner com nome temático; verificação SHA-256 da imagem original obrigatória. CI e inspeção física pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB — Olympus Titanium · Global Threat Defense:** arte Zeus existente como fundo global, painéis translúcidos e botões de relevo profundo, velocímetros e integração funcional preservados. Corrigido teste EICAR do instalador; nova validação pendente. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB revisão painel automotivo:** indicadores com ponteiros, inventário lógico do escopo, saldo estimado e ETA do scanner próprio, sem confundir armazenamento físico com cobertura. CI pendente. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB revisão ampliada:** pacote único ClamAV/FreshClam/C2PA, motores em conjunto, IA consultiva com revisão por indícios correlacionados, alerta de saída ClamAV, DROP persistente diário e melhoria de manutenção. CI e validação física pendentes; aprendizado real e proteção residente ainda não comprovados. [Detalhes](BUNDLED_314_LAB.md).

> **3.0.14 LAB revisão integrada:** motores próprios e ClamAV em paralelo, consulta Sysmon opcional, diagnóstico real separado do autoteste sintético. CI e teste físico pendentes. [Detalhes](BUNDLED_314_LAB.md).

> **25/11/2026 — candidato 3.0.14 LAB:** correção da dependência externa do ClamAV evidenciada em teste físico 3.0.13. Motor oficial incluído no instalador, atualização automática da base e testes reais via aplicativo instalado; CI pendente. [Estado e limites](BUNDLED_314_LAB.md). Não é release de produção.

> **25/11/2026 — 3.0.13 LAB candidato consolidado:** assinatura, varredura normal, atualização FreshClam sob demanda, quarentena revalidada e telemetria Sysmon opcional. CI e validação física pendentes. [Estado e limites](CONSOLIDATED_313_LAB.md). Não é release de produção.

> **25/11/2026 — candidato 3.0.12 LAB:** segunda etapa independente na varredura normal e relatório consolidado; CI pendente. [Evidência e limites](SIGNATURE_312_LAB.md). 3.0.11: ClamAV real aprovado em cinco testes EICAR/benigno no Linux; não comprova proteção real. Sem release de produção.

> **25/11/2026 — 3.0.11 LAB, candidato não aprovado:** integração de análise independente por ClamAV externo, relatório JSON separado, CI e teste físico pendentes. Não é proteção residente. [Evidência e limites](SIGNATURE_311_LAB.md). Preservar Defender e main.

# Histórico de versões — ZEUVORYX Windows


### 3.0.10 — desfragmentação e TRIM integrados
Titular esclarece que compactação significava desfragmentação. Implementação candidata: botão de diagnóstico e limpeza seletiva no ZEUVORYX; botão de otimização da unidade Windows via defrag.exe do diretório de sistema, parâmetros fixos /O /U /V (Windows escolhe mídia), UAC explícito só para ferramenta nativa, energia AC obrigatória, bloqueio durante varredura e exclusão mútua, conclusão pelo código de saída real. Sem compressão NTFS automática, sem forçar desfragmentação de SSD, sem alterar registro ou prometer aceleração. Nesta etapa não captura progresso percentual ou relatório nativo detalhado, nem testa operação real em disco físico; testes automatizados verificam argumentos e controles, execução física deve confirmar UAC e resultado. Referência https://learn.microsoft.com/windows-server/administration/windows-commands/defrag . Preservar gates e 3.0.9. CI pendente.


## 3.0.10 LAB — otimização integrada, não apenas atalhos (24/11/2026)
Solicitação: diagnóstico e otimização dentro do ZEUVORYX, seleção individual e confirmação de arquivos. Novo fluxo na visão geral e Ferramentas: duas amostras reais CPU/RAM, orientação por limiares explícitos (80% CPU, 85% RAM nas duas amostras; não diagnóstico causal), prévia até 200 .tmp antigos (>=7 dias) na pasta LocalAppData/Temp, enumeração até 5000 entradas, seleção inicialmente desmarcada, tamanho lógico/idade, confirmação de exclusão definitiva. Rejeitar caminhos de rede, reparse points, arquivos protegidos/ocultos/offline, hardlinks, bloqueados, seleção inválida, plano vencido (5 min), mudança de identidade/tamanho/horário; apagar por handle Windows verificado, não por segunda busca de caminho. Sem apagar documentos, sistema, registro, quarentena, desligar processos ou forçar RAM. Exibir removidos/ignorados/bytes lógicos, sem prometer aceleração. Acesso nativo SSD/HD e gerenciamento inicialização preservados; otimização física de unidade ainda depende de ferramenta Windows/consentimento, não motor autônomo. Teste de seleção, preservação de arquivos, plano vencido e alteração executado pelo CI em cinco ciclos e regressões, ainda não confirmado. Requisito REQ-011/EVO-039 parcial, ganho real e testes físicos pendentes. Fontes API: https://learn.microsoft.com/windows/win32/api/winbase/ns-winbase-file_disposition_info ; https://learn.microsoft.com/windows/win32/api/fileapi/nf-fileapi-setfileinformationbyhandle . Não promover nem distribuir antes de validação, preservar 3.0.9 e 43 requisitos.


## 3.0.10 LAB — feedback físico e central de otimização (24/11/2026)
Titular solicitou correção do robô acionado por autoteste, saldo decrescente do armazenamento, taxas arquivos/s e bytes/s, alertas de relatório em tempo real com som, abertura junto ao Windows e central de otimização. Candidato isolado windows-3.0.10-lab; preservar 3.0.9 (CI aprovado, teste físico parcial). Separação autoteste/observações consultivas; aprendizado contínuo e eficácia real não implantados, sem dados rotulados independentes. Saldo estimado máximo(0, ocupado - bytes contabilizados) apenas full, não universo elegível nem I/O físico. Taxas por deltas reais, reset por scan, som Windows ao novo achado de relatório, revisão e quarentena com confirmação após parada/conclusão. Startup selecionável no instalador, habilitado por padrão conforme solicitação, sem varredura automática. Central Ferramentas: limpeza .tmp existente com prévia/consentimento; acesso explícito a Otimizar Unidades (dfrgui), Limpeza de Disco (cleanmgr) e Gerenciador de Tarefas (Taskmgr) para inicialização. Windows escolhe TRIM/defrag conforme unidade; sem execução automática, registro, encerramento de processos, aumento de velocidade garantido, ou limpeza indiscriminada; tarefas de disco bloqueadas durante varredura. Não é motor de otimização próprio completo. Testes 5 ciclos de métricas, allowlist de ferramentas, migração real com fixtures 3.0.6/3.0.9, startup opt-out/opt-in, regressões anteriores; CI novo em validação. REQ-011/030/025/034 e EVO-039 parcialmente implementados, validação física e comparação antes/depois pendentes. Preservar CP-001–004, 43 REQ, assinatura/licenças, Defender e dados. Sem publicação ou download antes de CI e verificação do artefato. Metadados administrativos preservam 3.0.9 CI aprovado, Topics não impeditivos.


## Estado verificado — ZEUVORYX 3.0.9 LAB com instalador (24/11/2026, Brasília)

CI [45519151028](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45519151028), commit funcional 5115d20d53ab6fb7867f72d1b122e7a89a83391f, job 138886281969: 44/44 etapas concluídas com sucesso. Logs confirmam migração do instalador histórico 3.0.6 para 3.0.9, cinco ciclos de instalação/reinstalação, AppId e pasta mantidos, um desinstalador, hash do executável instalado igual ao compilado, preservação de marcador de dados e bloqueio de segunda instância (incluindo legado aberto primeiro). Teste de recuperação de quarentena e histórico reais ainda pendente; não há controle retroativo de portáteis legados abertos depois. 40 aprovações do teste IA em arquivos benignos; 45 aprovações dos três testes de relatório ao vivo; 15 aprovações do teste de instância única; 65 verificações de cores; 50M cenários sintéticos IA, QA20, 10M fraude, 50 raízes controladas, EICAR, regressões e abertura da interface com painel CPU/RAM. Não equivale a eficácia real ou certificação.

Artefato exato de laboratório [14979149692](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45519151028/artifacts/14979149692), ZEUVORYX-3.0.9-LAB-SETUP-TESTE-Windows-x64 (ZIP de 7685290 bytes, contendo ZEUVORYX-LAB-Setup-3.0.9.exe conforme workflow). SHA-256 ZIP informado pelo GitHub: 4074aea09fda5f56687e9d8d65a6cff2b16bf9ac8f63bacb22d30d83a5ffb6f0; SHA-256 EXE instalador registrado no runner: 6b736fc1f422f6b3f72b7cd6853873c14b12d4762396589a77c362addaa29a1b. Não houve recálculo local dos bytes nesta auditoria. Artefato não expirado na consulta; acesso pode requerer login. Candidato somente para teste controlado; não promover a release, atualização assinada ou distribuição pública antes dos gates CP-001–004. Teste físico integrado em Windows 10/11, cinco ciclos reais e comparação de desempenho, eficácia real, estabilidade prolongada, dados reais, assinatura, licença/SBOM e paridade macOS continuam pendentes. Instalador LAB não empacota C2PA; não afirmar pacote integral de todas as 43 REQ. Inno Setup usado apenas no laboratório, sem contratação; alternativa gratuita comercial precisa de validação. Preservar Defender ativo, não desativar SmartScreen. REQ-022 adiado e REQ-043 suspenso. Não apagar histórico.

Metadados observados: descrição pública ainda 3.0.8 LAB under validation; topics vazios; homepage https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme. Proposta: ZEUVORYX Antivirus — Experimental Windows 3.0.9 LAB, CI validated, physical testing pending. macOS LAB separate. Complementary to Microsoft Defender. Topics propostos: windows, golang, security, malware-scanner, cybersecurity, antivirus-research, desktop. Escrita administrativa ainda indisponível; não afirmar correção efetiva.


## ZEUVORYX 3.0.9 LAB — identidade funcional autorizada (24/11/2026)
Titular determinou 3.0.9, não 3.0.8 R5. Novo candidato independente windows-3.0.9-lab, derivado da revisão cumulativa 3.0.8 R5 (a96d1e70dc1ce6350413ea89efce1b95752dc5c8) ainda não aprovada. Preserva painel CPU/RAM/disco/relógio, quarto quadro de armazenamento, segurança em camadas com pontos coloridos (sem câmera), ajuda offline, energia e IA consultiva em cada análise com mascote animado conforme atividade real. Identidade atualizada no motor, UI, atualizador, auditoria (preservado diretório histórico), logs, workflow, links e nomes de artefatos; gates de identidade e regressões existentes mantidos. Nomes internos históricos de arquivos e testes permanecem para rastreabilidade. CI e validação física pendentes; nenhuma afirmação de eficácia, aprendizado contínuo ou proteção residente comprovada. Pacote portátil LAB somente, sem instalador ou release pública; 3.0.8 e 3.0.7 preservadas. Pendências cumulativas continuam vigentes. Descrição pública proposta: ZEUVORYX Antivirus — Experimental Windows 3.0.9 LAB under validation. macOS LAB separate. Complementary to Microsoft Defender. Escrita administrativa About/Topics indisponível no conector; não afirmar alteração real.


## Auditoria cumulativa 22–24/11/2026 — 3.0.8 LAB R3 integrada (candidata)
Reconciliados memorando central, matriz de 43 REQ (REQ-022 adiado, REQ-043 suspenso) e EVO-038–041. Usuário rejeitou R1 por ausência do painel e de atividade visível da IA. R2 introduziu CPU/RAM/disco/relógio nativos, CI separado 45515168910. R3 preserva R2 e acrescenta quarto quadro dos contadores, capacidade/ocupado/livre dos volumes fixos com letra acessíveis e deduplicados por GUID, contagem de omitidos; volume analisado reaproveita contador existente; total elegível/restante indeterminado até enumeração confiável. Integra ajuda local 124 artigos PT/EN/ES/JA, 140 verificações de busca, aviso de cobertura de assinaturas reais (sem adicionar base não validada), solicitação de energia durante scan completo inicialmente na tomada, sem manter tela ligada. IA: contadores reais de inferências sobre evidência heurística, concluídas/falhas/última atividade/índice/modelo, animação quando há trabalho observado, autoteste sintético acionável e separado, sem fabricar números de detecção/treino. Modelo permanece consultivo; aprendizagem contínua não implantada. Gate exige presença do painel IA/ajuda/armazenamento e renderização de métricas CPU/RAM, além de testes de contadores concorrentes e regressões anteriores. CI, validação visual/física e eficácia pendentes. Mantém limpeza .tmp confirmada existente, não declara central de manutenção completa. Não publicar ou gerar instalador. Sem contratação paga. R3 isolada para não cancelar CI R2 nem alterar 3.0.7/main funcional/Macintosh. Pendências explícitas: IA contínua validada, residente/autostart/bandeja, antiransomware/bloqueio, memória/processos, base ampla de assinaturas, cache/pausa/retomada, alertas e exportação durante scan, ETA/cobertura, otimização completa, cinco estrelas/estatísticas globais, atualização assinada de produção e instalador, ícone PE, idiomas adicionais, licenças/lojas e cinco ciclos físicos. Não declarar conclusão geral.


## 3.0.8 LAB R2 — correção do painel de desempenho (24/11/2026)
Titular recusou R1 por não cumprir painel de desempenho. R2 candidata: painel na visão geral após os comandos, medição nativa Windows de CPU por delta GetSystemTimes, RAM física total/disponível/em uso por GlobalMemoryStatusEx, capacidade do volume Windows por GetDiskFreeSpaceExW, relógio local, medidores semicirculares, PT/EN/ES, sem rede, sem varredura obrigatória, amostra a cada 3 s apenas na página visível, cache nativo de 2 s e disco 15 s. Dados indisponíveis não viram zeros. CPU inicial aguarda segunda amostra. Disco é capacidade, não atividade I/O; RAM disponível não é análise de conteúdo de memória. Mantém motor, controles e versões anteriores, sem instalador. Gate adicional: controles únicos, sintaxe JS, testes Go nativos e marcador de renderização CPU/RAM real no smoke Windows. CI e validação visual/física pendentes. R1 não atende a este requisito; não oferecer como R2. R2 é revisão LAB da base 3.0.8, não release de produção nem atualização automática. Demais requisitos cumulativos continuam pendentes até evidência específica (processos/memória, manutenção, estatísticas globais, proteção residente, validação integrada etc.).


## 3.0.8 LAB R1 — CI aprovado, piloto físico pendente

24/11/2026 — CI 3.0.8 LAB R1 aprovado na [execução 45513126955](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45513126955), commit bfdc766b80b75a13c8d2198fa7356d96df4ec8ee. ZIP portátil x64 exclusivamente para teste rápido autorizado: [artefato 14976792219](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45513126955/artifacts/14976792219), 6.883.070 bytes; SHA-256 do ZIP conferido nos bytes baixados: 9c5f62efc583f6e8fe18691c008f8bf495cd9b94fcacbf58431e74e94ae6eb5e; CRC íntegro. SHA-256 do EXE confere com o manifesto: 98d07e58e2780d3d1ee0211f9d65869aa09928693e0dd5272c9f5f7f93110cbe. CI aprovou regressões de leitura/PE (30 rodadas cada), 50 regressões de varredura, 10 repetições, 5 rodadas de links, EICAR, cenários sintéticos, build e smoke desktop. Não equivale a proteção real certificada. Testes físicos, desempenho comparativo, cinco ciclos integrados e demais gates pendentes; nenhum instalador, atualização assinada ou release autorizada. Manter Defender e SmartScreen ativos, extrair ZIP em pasta separada e executar apenas rápida em ambiente autorizado.

## 3.0.8 LAB — intervenção A (histórico)

- Evita entropia desnecessária; preserva regras e hash integral. Limita leitura individual a 256 KiB; separa cancelamento voluntário do erro I/O no desktop. Novos testes e microbenchmarks; desempenho físico e eficácia não comprovados.

## 3.0.7 LAB — evidência física parcial; 3.0.8 LAB em preparação (24/11/2026)

- CI 45507766010 aprovado no commit e8bd034; teste rápido físico parcial: 19.701 arquivos, 13,05 GiB, 10min23s, 22,48 MB/s, três bloqueios de compartilhamento e um cancelamento voluntário, exportação JSON bem-sucedida. Nenhum alerta ou falha interna registrado; eficácia não comprovada.
- Ramificação 3.0.8 alinhada à base corrigida, sem nova compilação; otimização, cobertura e validação pendentes conforme memorando. Nenhum instalador ou release 3.0.8.


## 3.0.7 LAB R1 — em validação, não liberado (24/11/2026)

- Parser PE com limites explícitos e regressões PE32/PE32+ (20 casos, 30 repetições locais).
- Identidade candidata sincronizada; CI integral, desempenho e Windows físico pendentes. Sem novo instalador.

O histórico detalhado, critérios e pendências estão no [memorando permanente](MEMORANDO_DESENVOLVIMENTO.md). Datas conforme GitHub; início de concepção anterior ao primeiro commit não confirmado.

| Versão | Evolução |
| --- | --- |
| Base/2.1 — 23/11/2026 | Fontes Go, scanner, PE, quarentena, interface, arte, workflow e correções de compilação. |
| 3.0.1 Competitive | Otimização, filtros, métricas, heurísticas e integração Windows; base histórica preservada no Git. |
| 3.0.2 | IA local experimental, três idiomas, assinatura visual de autoria, laboratórios sintéticos e testes. |
| 3.0.3 LAB | Fundamentos de atualização/estatísticas assinadas, política de remediação, diagnósticos locais e arte oficial. |
| 3.0.4 LAB | Descoberta de pré-releases e continuidade da instalação LAB. |
| 3.0.5 LAB | Relatório identificado, contagem de erros, histórico autenticado e avaliação local. |
| R2 | Olympus Silver com Zeus/templo, correção de IDs, download manual. |
| R3 | Atualizador assinado candidato, instalador e teste de reinstalação. |
| R4 | Confirmação da atualização ao reabrir a versão-alvo. |
| R5 | QA20, regressões de links, verificações Windows e identidade própria da compilação. |

## R5 — compilação validada, 24/11/2026
- [Execução 45419964764](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45419964764) — sucesso; commit 11cd939ff0944bf2da9a81f6f4bc166559e5384b.
- Gate de identidade 3.0.5, regressões, testes repetidos, QA20, build e instalação de teste aprovados.
- Artefato completo 14934540577: 33.730.421 bytes; hash registrado c42366ea44b6ac25c302b92a1fdbacb237c01224eb8b4e13b3a2e34ada19fcf0.
- Próxima revisão: painel operacional no topo, gráficos e números em destaque, botões 3D compactos. Planejada; não entregue pelo build acima.
- Não confundir aprovação do CI com eficácia independente, atualização de produção ou distribuição pública.

## Consolidação e continuidade — 24/11/2026
- Windows 3.0.5 LAB R5: [execução 45436304817](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45436304817) aprovada na main, commit 214a6de2586433176987efdad8147ce3a1b02c41. [Artefato 14942002196](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45436304817/artifacts/14942002196), 33.725.391 bytes, SHA-256 informado pelo GitHub ae703ec4d3460fe0126102f7ed334df13015571b50e36f9e28e6e72f8eb993ff. [Regressão de links 45436304882](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45436304882) aprovada.
- Macintosh 3.0.3 Intel: compilação histórica aprovada; reteste ARM64 pendente. Macintosh 3.0.5 LAB candidato: análise consultiva de links portada, CLI/UI e gate de versão; [execução 45437873318](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45437873318) na fila nesta consulta. Não equivale a paridade ou aprovação final.
- Regra permanente ampliada: padronização, auditoria de impacto, memorando vivo, pesquisa técnica e melhoria contínua, sincronização e verificação de metadados. About/Topics/Website ainda requerem intervenção manual conforme [ABOUT_GITHUB.md](ABOUT_GITHUB.md).
- Nenhuma nova compilação ou alteração funcional por esta revisão documental.

## Protocolo de engenharia e conferência de CI — 24/11/2026
- Expressão de referência do titular registrada e nove controles ZVX-STD definidos nos memorandos, com referências públicas. Implementação técnica adicional permanece no backlog; nenhuma certificação reivindicada.
- Windows 3.0.5 R5 aprovado; fundamentos com Windows/Linux aprovados e macOS updater cancelado. Macintosh 3.0.3 ARM64 novamente cancelado. Macintosh 3.0.5: regressão portátil e compilação Intel aprovadas, ARM64 pendente. About ainda requer edição manual.


### Conferência de CI — 24/11/2026

Macintosh 3.0.5 LAB: regressão portátil Linux e compilação Intel aprovadas; Apple Silicon ARM64 cancelado na tentativa anterior, sem etapas registradas e com log indisponível (404). Reteste exclusivo solicitado e aceito pelo GitHub em 24/11/2026; resultado ainda não confirmado. Não há causa de código comprovada. [Execução 45437873318](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45437873318). [Artefato Intel 14943370193](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45437873318/artifacts/14943370193), 4.283.792 bytes, SHA-256 registrado pelo GitHub `965da629bf97f885a7df1de2434211f3342d82ba4e286f1a1fb52f946bc3f767`. Somente para laboratório; sem validação integral em Macs reais ou assinatura de produção.

## ZVX-EVO-001 — primeira revisão do protocolo, 24/11/2026
- Auditoria Windows/macOS e metadados, pesquisa actionlint, govulncheck e atestação de artefatos; propostas registradas, sem implantação funcional. AGENTS.md adiciona orientações e links canônicos. Windows e Macintosh Intel 3.0.5 LAB aprovados em CI; ARM64 pendente; macos-updater cancelado. About requer edição manual. Sem novo build/release.

- ZVX-EVO-002: documentação sincronizada para distinguir candidato Macintosh 3.0.5, histórico 3.0.3 e cancelamento ARM64; reteste solicitado. Sem alteração de código ou versão.


### 24/11/2026 — ajustes candidatos pós-varredura completa (ZVX-EVO-003)
- Identificação do commit de compilação nos relatórios JSON; navegação manual para pacotes Windows LAB em Actions mesmo sem Releases; mensagens nos três idiomas e teste de regressão para releases vazios/mesma versão. Sem publicação, sem alteração da política de assinatura; aprovação do novo build e validação manual pendentes. Ver memorando central.


### 24/11/2026 — ZVX-EVO-004 candidato pós-varredura
- Olympus Silver: controles de varredura, métricas e gráfico reposicionados no painel inicial; botões compactos com efeito 3D em CSS, estados de foco e pressionado; sem novos recursos externos. Exibe erros, ignorados, duração e hashes distintos/repetidos ao concluir. Não altera ou elimina alertas individuais.
- Scanner: categorização de erros nativos no percurso de discos; uma nova tentativa para sharing/lock violation Windows, cancelável e sem elevar privilégios. Testes positivos/negativos e regressões adicionados. Preservados AppId, assinatura exigida, versão-base 3.0.5 e R5 anterior. Validação em andamento; nenhuma release promovida.

- ZVX-EVO-005: corrigida âncora do gerador de retry após gofmt, causa comprovada no log de 45445139048. Reteste obrigatório.

- ZVX-EVO-006: candidato consulta DROP oficial IPv4/IPv6, validação de formato/idade, limites, atribuição e busca local de IP; testes novos e inventário de fontes. Sem bloqueio automático, amostras de malware ou release.

- Ajuste de frequência DROP para 24h; seed opcional com validação e coleta manual de dados oficiais separada, sem alegar base preenchida.


## ZVX-EVO-007 — fechamento pós-compilação, 24/11/2026
- Windows R5 aprovado: [45447823825](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45447823825), commit `07373e9c538794c5f14a3bc13ad85206d3049bc9`. ZIP 14946014706, 33793191 bytes, SHA-256 `7232a6b12003b23a0e4de8a15e188d528533a63b15f11c93ea41771fa33111cb` confirmado no arquivo baixado e CRC íntegro. Instalador 15497251 bytes, SHA-256 `e90bedcbbcdd4cbb41020fac39b93d867beb0d4ebef884ff103e96632451ef39`; PE sem certificado Authenticode. Cinco rodadas links, dez repetições, QA20, 50M sintético, build e reinstalação passaram. Coleta DROP 45447823809 falhou por validade temporal; não relaxar validação. Sem release, sem alteração funcional.

- ZVX-EVO-008 (planejado): cinco estrelas fixas, seleção explícita, avaliação única persistente por instalação e deduplicação; nenhuma nota inicial contabilizada. Implementação e testes na próxima revisão funcional.

- ZVX-EVO-009 (planejado): central mundial de estatísticas/avaliações entre canais, métricas de proteção verificadas, arquitetura e gates em GLOBAL_SECURITY_INTELLIGENCE.md. Sem implantação ou alteração funcional.

- ZVX-EVO-010 (obrigatório na próxima revisão funcional): sincronização mundial ultraleve, consentimento e criptografia, dados mínimos, envio diário, testes ponta a ponta de privacidade, consumo e paridade entre canais. Especificação atualizada; serviço ainda não implantado.

- ZVX-EVO-011 (planejado): botão lateral Avaliação e resultados, painel funcional Olympus 3D estático, estrelas e gráficos baseados exclusivamente em dados reais, seleção Local/Mundial e testes de interação/desempenho. Conceito visual aprovado; implantação na próxima revisão funcional.

- ZVX-EVO-012 (próxima revisão): correção do caminho de atualização, catálogo LAB com link exato aprovado, sequência de revisão e integração local/mundial de avaliação e métricas via contrato API. Especificado, não implantado.

- ZVX-EVO-013: primeiro teste rápido em Windows real; candidato de retry nativo limitado 50/150 ms, testes de cancelamento e erros finais, privacidade de relatórios e métricas de manutenção planejadas. CI pendente; preservado pacote anterior.

- ZVX-CP-001: política pétrea de eficiência e continuidade cumulativa; preservar requisitos, medir e testar evoluções sem regressão, registrar evidências e limitações. Somente documentação.

- ZVX-EVO-015: incidente de encerramento simultâneo reportado em dois PCs Windows; investigação crítica, diagnóstico local e testes de estabilidade previstos. EVO-013 CI aprovado, causa do encerramento ainda desconhecida.

- ZVX-EVO-016: investigação de encerramentos na varredura completa; candidato de contenção de panic recuperável por arquivo e teste, sem causa confirmada; CI pendente.


### 3.0.5 LAB — candidato EVO-017 (não publicado)
- Diagnóstico local de encerramento, checkpoints numéricos e perfil de memória/concorrência para Windows de dois núcleos. Causa e eficácia ainda pendentes de CI e piloto.


### 3.0.6 LAB R1 — EVO-018 (candidato)
- Identidade nova, teste de atualização real, perfil WebView2 separado, diagnóstico de abertura, consulta de atualização manual e gate de varredura controlada. CI e piloto físico pendentes.


## 3.0.8 LAB R4 — correção de interpretação: Segurança em camadas (24/11/2026)
Titular esclareceu inequivocamente que não pediu câmera: a solicitação é na tela Segurança em camadas, com Consultar proteção, Abrir Segurança do Windows, Verificar Windows Update. A ramificação equivocada windows-3.0.8-camera-lab NÃO deve ser integrada, distribuída nem usada como base; seu requisito de câmera foi invalidado pelo titular. R4 correta parte da revisão integrada R3 e mantém todos seus componentes. Cada linha do diagnóstico existente recebe ponto colorido e texto original: verde ativado/bloqueio, vermelho desativado/não verificado/consulta indisponível, amarelo auditoria/aviso/modo intermediário, azul informação técnica. BitLocker On/Off normalizado para Ativado/Desativado. RDP desativado pode ser configuração desejável; cor descreve estado, não risco ou vulnerabilidade. Consulta somente leitura, sem alterar políticas, permissões, Defender ou Windows. Teste Node de classificação (13 casos x 5) e controles preservados, gate de identidade sem painel de câmera. CI e validação visual/física pendentes. Nenhum instalador ou lançamento. Manter memorando integral e demais pendências da R3.

## ZEUVORYX 3.0.8 LAB R5 — IA ativa e mascote funcional (24/11/2026)
Diagnóstico de fonte: a IA anterior era chamada exclusivamente após alerta heurístico com vetor não nulo; uma varredura sem alertas podia executar zero inferências. R5 candidata desloca a chamada real de adaptive.Observe para antes do limiar de alerta, avaliando o vetor de características já calculadas em cada chamada concluída de analyze, inclusive arquivos sem alerta. Não relê arquivos, não altera pontuação de risco, veredito, quarentena ou política de proteção. Contadores medem avaliações de modelo, não arquivos únicos (ZIP e releituras podem gerar chamadas adicionais). Autoteste sintético único na abertura, separado das inferências de arquivo. Mascote SVG/CSS leve na visão geral e Motor e IA: em pé levantando pesos apenas quando o backend indica avaliação em andamento ou aumento real no contador entre amostras; deitado descansando em espera, falha identificada separadamente; texto, contador, última avaliação, versão, sucesso, falhas e autoteste. Amostragem de 2 s nas páginas visíveis; respeita movimento reduzido. Nenhuma animação representa proteção comprovada, aprendizado contínuo ou treino fictício. Aprendizado persistente e proteção residente continuam pendentes (REQ-029/030/031), assim como gates de eficácia e desempenho. Teste integrado exige três avaliações reais em três arquivos benignos sem produzir alerta; regressões anteriores mantidas. CI/visual/físico pendentes. R5 parte da R4 correta de segurança em camadas, sem recurso de câmera. Nenhuma distribuição, contratação ou instalador. Não entregar como aprovado até verificar resultado e pacote.


## 3.0.9 LAB — alertas, cobertura, falhas e histórico durante varredura (24/11/2026)
Reiteração de EVO-041: alertas e falhas só apareciam no fim; a tela desabilitava exportação durante execução e cobertura aparecia fora do quadro. Novo candidato isolado windows-3.0.9-live-lab, sem interromper CI anterior. Motor publica snapshots incrementais durante varreduras rápida/completa e customizada, com mutex e cópia de novos alertas/erros; contador real, estado parcial, escopo, volume, ignorados e falhas. Interface limita visualização em execução aos últimos 500 alertas e 20 erros; exportação JSON conserva todos os detalhes retidos pelo motor, inclusive limites de erros existentes, com snapshot_at/in_progress/partial; fim/cancelamento mantêm auditoria final. Histórico exibe contagens e exporta relatório salvo autenticado, somente local. Quadro cobertura e falhas reposicionados dentro da visão geral, quebra de linhas e área de detalhes rolável; sem porcentagem inventada. Não confundir itens ignorados com ameaça. Testes 5 ciclos de snapshot, exportação e alertas antes do fim, custom scan e regressões cumulativas. CI/validacao visual, concorrência e impacto físico pendentes; não declarar aprovação. Sem retomada após crash nesta alteração, nem garantia de cobertura integral; REQ-003/012/027/EVO-041 permanecem abertos até validação. Sem publicação ou instalador.


## 3.0.9 LAB — restaurar instalador e instância única (24/11/2026)
Titular observou 3.0.6 e 3.0.8 abertas simultaneamente. Confirmado: pacote 3.0.8 portátil não substitui instalação anterior. Restaurado candidato de instalador Inno Setup gratuito com AppId ZEUVORYX.Desktop.Lab303, pasta anterior, atalhos e dados preservados, sem varredura automática. Mutex por sessão comum às versões futuras, verificação de processo legado de nome ZEUVORYX.exe na mesma sessão, sem finalizar processos à força; nova versão recusa abertura enquanto outra estiver aberta. Versões portáteis antigas não possuem guarda e ainda podem abrir depois da nova; não apagar cópias em Downloads nem prometer controle retroativo. Orientar fechar as versões anteriores. CI deverá baixar artefato histórico 3.0.6 14960924262 com SHA256 conferido, instalar 3.0.6, testar bloqueio de nova instância enquanto antiga está aberta, encerramento voluntário, cinco ciclos de instalação/reinstalação, versão/registro/hash/desinstalador único e preservação de marcador local, bloqueio com 3.0.9 aberta. Somente candidato LAB sem publicação/assinatura automática; testes físicos, dados reais de quarentena/histórico e recuperação pendentes. Não alterar Defender nem desativar SmartScreen. Preservar correções de relatório ao vivo e demais requisitos. Branch windows-3.0.9-install-lab independente, CI anterior preservado. About/Topics administrativos ainda indisponíveis.
