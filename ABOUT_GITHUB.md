# Metadados oficiais — ZEUVORYX SHIELD (26/12/2026)

- Título de apresentação: ZEUVORYX SHIELD — Segurança complementar inteligente para Windows.
- Nome técnico GitHub: `zeuvoryx-windows` (preservar URL e referências).
- Descrição proposta para About: ZEUVORYX SHIELD — Complementary Windows security scanner, local diagnostics and offline Zeus AI (LAB). Created & engineered by Leonardo A. Botelho.
- Tópicos propostos: windows, cybersecurity, security-scanner, golang, webview2, local-ai, offline-first.
- Website atual: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme — manter até existir endereço oficial aprovado.
- Estado real consultado: repositório público, default branch main, descrição anterior em inglês, topics vazios. A integração GitHub não oferece escrita de metadados administrativos; não apresentar proposta como aplicada sem nova confirmação remota.
- Release comercial/assinatura/homologação física: não autorizadas por este bloco; 3.0.27 LAB é candidato em desenvolvimento.

## Histórico preservado

## 3.0.19 LAB — integração dos 32 artigos e validação do candidato

Descrição proposta: ZEUVORYX 3.0.19 LAB | Windows x64 | Quarentena com integridade SHA-256, diagnóstico dos motores e Arcade offline. Topics: antivirus, windows, golang, clamav, endpoint-security. Escrita administrativa recusada pela integração (403).

## 3.0.17 LAB — integração complementar verificada (26/11/2026)

Descrição proposta: ZEUVORYX Antivirus | Olympus Titanium | Windows x64 | 3.0.17 LAB experimental | ClamAV integrado e diagnóstico local | Leonardo A Botelho. Topics: antivirus, windows, golang, clamav, endpoint-security. A escrita administrativa retornou HTTP 403. Homepage e visibilidade pública confirmadas. [CI do candidato](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45850320492).

## Metadados para o candidato 3.0.16 LAB

Descrição proposta: ZEUVORYX Antivirus | Olympus Titanium | Windows x64 | 3.0.16 LAB experimental, em validação física | ClamAV integrado e diagnóstico local | Leonardo A Botelho.

Topics propostos: antivirus, windows, golang, clamav, endpoint-security. Homepage pública confirmada em https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme. Gravação da descrição administrativa recusada pela integração com HTTP 403. O repositório continua público.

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

# Referência atual

ZEUVORYX Windows — 3.0.15 LAB, revisão corretiva — 25/11/2026
Código candidato: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/commit/ad42721210a22afda99796d54a91eeb540fe6aed
Testes dos módulos aprovados: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45661075714
CI integral em andamento na consulta: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45661075658 (40/47 etapas aprovadas). Sem novo instalador liberado nesta consulta. Teste físico ainda pendente. A revisão anterior apresentou interrupção de varredura no PC. Manter Defender ativo e não promover release pública. As fontes atuais estão na ramificação lab-fieldlearn-20261125; main é base histórica com documentação atual. Não misturar árvores nem alterar nomes de pastas. Datas antigas significam último commit, não necessariamente código desatualizado. About confirmado 3.0.15 LAB, Topics vazios na última consulta.

--- Histórico anterior: não utilizar como instrução de instalação atual ---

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

# Metadados públicos — conferência obrigatória a cada revisão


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

Última conferência: 24/11/2026. Repositório compartilhado ZEUVORYX Windows e Macintosh (LAB).

## Valores efetivamente observados

- Description: ZEUVORYX Antivirus — Experimental Windows security scanner in Go. 3.0.8 LAB under validation. macOS LAB separate. Complementary to Microsoft Defender.
- Topics: vazio.
- Website/Homepage: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme
- Ramificação padrão: main.
- Visibilidade: pública; não alterar sem autorização.

## Valores propostos — ação manual pendente

Description (Descrição):
> ZEUVORYX — experimental Windows 3.0.5 LAB R5 security scanner and macOS LAB candidate. SHA-256, heuristics, advisory threat intelligence, reversible quarantine and Olympus Silver. Complementary to OS security; not certified.

Topics (Tópicos), separados por espaços:
`cybersecurity windows macos golang swift swiftui malware-analysis security-scanner antivirus file-scanner heuristics quarantine sha256 desktop-application webview2 github-actions experimental threat-intelligence`

Website:
https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme

## Procedimento no iPhone (Safari)

1. Abra https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows autenticado como titular.
2. Na página principal, localize About/Sobre e toque na engrenagem; se não aparecer, solicite a versão para computador no menu do Safari.
3. Cole a Description, o Website e os Topics nos respectivos campos; confirme cada tópico se a interface solicitar. Salve as alterações.
4. Não alterar visibilidade, permissões, licença, opções de distribuição ou publicações sem autorização. Releases de produção não aprovadas não devem ser anunciadas.
5. Após salvar, conferir novamente os valores efetivos no GitHub. Este arquivo não modifica automaticamente os campos administrativos.

A integração disponível não oferece operação de edição administrativa de About/Topics/Website. O memorando permanente exige atualização e verificação após toda revisão, com registro de impedimentos e ações manuais.

- ZVX-EVO-004: candidato incremental Windows 3.0.5 LAB identificado por commit; descrição pública continua referindo-se ao R5 previamente aprovado até nova aprovação. Não promover candidato por meio dos metadados.

- ZVX-EVO-007: valores reais reconferidos 24/11/2026; descrição antiga mantida pelo GitHub, tópicos e homepage vazios, main pública, has_downloads=false, zero releases. CI Windows 45447823825 aprovado; consulta DROP consultiva compilada, seed real não obtido. Texto proposto atualizado sem alegar bloqueio residente ou paridade macOS. Exibições de Releases/Packages/Deployments: conferir na engrenagem About pelo titular; sem release autorizada não anunciar lançamento. Nenhuma edição administrativa realizada pela integração.

- EVO-018: 3.0.6 LAB R1 é candidato, não substituir descrição pública aprovada antes dos gates. Macintosh permanece 3.0.5 LAB. A integração não permite edição administrativa dos campos públicos.

## Proposta de metadados da próxima versão (EVO-018)

Descrição para atualização pública quando o candidato Windows for aprovado: ZEUVORYX — Experimental Windows 3.0.6 LAB R1 security scanner in Go; macOS 3.0.5 LAB candidate. SHA-256, heuristics, reversible quarantine and advisory AI. Complementary to Microsoft Defender; not certified.

Topics sugeridos: zeuvoryx, antivirus, security, windows, golang, malware-scanner, cybersecurity, macos. Website: manter vazio até existir página oficial aprovada. Não promover versão por metadados antes da validação. Campos reais consultados: descrição 3.0.5 LAB R5, topics vazios, homepage vazia; edição administrativa não disponível nesta integração. Caminho: página principal do repositório > About > engrenagem.

## Estado e texto proposto vigente — piloto 3.0.7 / preparação 3.0.8

24/11/2026. Candidato Windows 3.0.7 LAB com CI aprovado e piloto rápido parcial; 3.0.8 apenas preparação. Não anunciar proteção residente, certificação ou versão definitiva. Obrigatório verificar as descrições em toda revisão, sem novo lembrete do titular.

Description (copiar integralmente):
> ZEUVORYX — Experimental Windows security scanner in Go. 3.0.7 LAB: CI passed, validation ongoing; 3.0.8 in preparation. macOS LAB separate. Complementary to Microsoft Defender; not certified.

Topics: `zeuvoryx antivirus security windows golang malware-scanner cybersecurity macos experimental`

Website: https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows#readme

Campos administrativos não editáveis pelo conector atual; titular pode aplicar em About/Sobre > engrenagem. A gravação deste arquivo não altera os campos efetivos. Revalidar após alteração. Nenhuma publicação autorizada.


## Proposta vigente — 3.0.8 LAB intervenção A

Description: ZEUVORYX — Experimental Windows security scanner in Go. 3.0.7 LAB pilot partial; 3.0.8 LAB candidate under validation. macOS LAB separate. Complementary to Microsoft Defender; not certified.

Topics e Website conforme proposta anterior; campos administrativos pendentes de edição e verificação. Nenhuma release definitiva.


## Conferência vigente — CI 3.0.8 LAB R1

24/11/2026 — CI 3.0.8 LAB R1 aprovado na [execução 45513126955](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45513126955), commit bfdc766b80b75a13c8d2198fa7356d96df4ec8ee. ZIP portátil x64 exclusivamente para teste rápido autorizado: [artefato 14976792219](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/45513126955/artifacts/14976792219), 6.883.070 bytes; SHA-256 do ZIP conferido nos bytes baixados: 9c5f62efc583f6e8fe18691c008f8bf495cd9b94fcacbf58431e74e94ae6eb5e; CRC íntegro. SHA-256 do EXE confere com o manifesto: 98d07e58e2780d3d1ee0211f9d65869aa09928693e0dd5272c9f5f7f93110cbe. CI aprovou regressões de leitura/PE (30 rodadas cada), 50 regressões de varredura, 10 repetições, 5 rodadas de links, EICAR, cenários sintéticos, build e smoke desktop. Não equivale a proteção real certificada. Testes físicos, desempenho comparativo, cinco ciclos integrados e demais gates pendentes; nenhum instalador, atualização assinada ou release autorizada. Manter Defender e SmartScreen ativos, extrair ZIP em pasta separada e executar apenas rápida em ambiente autorizado.

Campos efetivos conferidos via API: descrição 3.0.8 LAB under validation, homepage preenchida, tópicos vazios, main padrão. Descrição e homepage efetivas coerentes com candidato, sem alegar aprovação física. Tópicos ainda pendentes; integração não expõe escrita administrativa. Nenhuma edição administrativa realizada neste fechamento.


## 3.0.8 LAB R2 — correção do painel de desempenho (24/11/2026)
Titular recusou R1 por não cumprir painel de desempenho. R2 candidata: painel na visão geral após os comandos, medição nativa Windows de CPU por delta GetSystemTimes, RAM física total/disponível/em uso por GlobalMemoryStatusEx, capacidade do volume Windows por GetDiskFreeSpaceExW, relógio local, medidores semicirculares, PT/EN/ES, sem rede, sem varredura obrigatória, amostra a cada 3 s apenas na página visível, cache nativo de 2 s e disco 15 s. Dados indisponíveis não viram zeros. CPU inicial aguarda segunda amostra. Disco é capacidade, não atividade I/O; RAM disponível não é análise de conteúdo de memória. Mantém motor, controles e versões anteriores, sem instalador. Gate adicional: controles únicos, sintaxe JS, testes Go nativos e marcador de renderização CPU/RAM real no smoke Windows. CI e validação visual/física pendentes. R1 não atende a este requisito; não oferecer como R2. R2 é revisão LAB da base 3.0.8, não release de produção nem atualização automática. Demais requisitos cumulativos continuam pendentes até evidência específica (processos/memória, manutenção, estatísticas globais, proteção residente, validação integrada etc.).

Proposta administrativa: 3.0.8 LAB R2 candidate under validation. Tópicos permanecem pendentes; descrição administrativa não editável por este conector.


## Auditoria cumulativa 22–24/11/2026 — 3.0.8 LAB R3 integrada (candidata)
Reconciliados memorando central, matriz de 43 REQ (REQ-022 adiado, REQ-043 suspenso) e EVO-038–041. Usuário rejeitou R1 por ausência do painel e de atividade visível da IA. R2 introduziu CPU/RAM/disco/relógio nativos, CI separado 45515168910. R3 preserva R2 e acrescenta quarto quadro dos contadores, capacidade/ocupado/livre dos volumes fixos com letra acessíveis e deduplicados por GUID, contagem de omitidos; volume analisado reaproveita contador existente; total elegível/restante indeterminado até enumeração confiável. Integra ajuda local 124 artigos PT/EN/ES/JA, 140 verificações de busca, aviso de cobertura de assinaturas reais (sem adicionar base não validada), solicitação de energia durante scan completo inicialmente na tomada, sem manter tela ligada. IA: contadores reais de inferências sobre evidência heurística, concluídas/falhas/última atividade/índice/modelo, animação quando há trabalho observado, autoteste sintético acionável e separado, sem fabricar números de detecção/treino. Modelo permanece consultivo; aprendizagem contínua não implantada. Gate exige presença do painel IA/ajuda/armazenamento e renderização de métricas CPU/RAM, além de testes de contadores concorrentes e regressões anteriores. CI, validação visual/física e eficácia pendentes. Mantém limpeza .tmp confirmada existente, não declara central de manutenção completa. Não publicar ou gerar instalador. Sem contratação paga. R3 isolada para não cancelar CI R2 nem alterar 3.0.7/main funcional/Macintosh. Pendências explícitas: IA contínua validada, residente/autostart/bandeja, antiransomware/bloqueio, memória/processos, base ampla de assinaturas, cache/pausa/retomada, alertas e exportação durante scan, ETA/cobertura, otimização completa, cinco estrelas/estatísticas globais, atualização assinada de produção e instalador, ícone PE, idiomas adicionais, licenças/lojas e cinco ciclos físicos. Não declarar conclusão geral.
Proposta administrativa: ZEUVORYX — Experimental Windows 3.0.8 LAB R3 under validation; macOS separate. Complementary to Microsoft Defender. Tópicos administrativos pendentes.

## 3.0.8 LAB R4 — correção de interpretação: Segurança em camadas (24/11/2026)
Titular esclareceu inequivocamente que não pediu câmera: a solicitação é na tela Segurança em camadas, com Consultar proteção, Abrir Segurança do Windows, Verificar Windows Update. A ramificação equivocada windows-3.0.8-camera-lab NÃO deve ser integrada, distribuída nem usada como base; seu requisito de câmera foi invalidado pelo titular. R4 correta parte da revisão integrada R3 e mantém todos seus componentes. Cada linha do diagnóstico existente recebe ponto colorido e texto original: verde ativado/bloqueio, vermelho desativado/não verificado/consulta indisponível, amarelo auditoria/aviso/modo intermediário, azul informação técnica. BitLocker On/Off normalizado para Ativado/Desativado. RDP desativado pode ser configuração desejável; cor descreve estado, não risco ou vulnerabilidade. Consulta somente leitura, sem alterar políticas, permissões, Defender ou Windows. Teste Node de classificação (13 casos x 5) e controles preservados, gate de identidade sem painel de câmera. CI e validação visual/física pendentes. Nenhum instalador ou lançamento. Manter memorando integral e demais pendências da R3.

## ZEUVORYX 3.0.8 LAB R5 — IA ativa e mascote funcional (24/11/2026)
Diagnóstico de fonte: a IA anterior era chamada exclusivamente após alerta heurístico com vetor não nulo; uma varredura sem alertas podia executar zero inferências. R5 candidata desloca a chamada real de adaptive.Observe para antes do limiar de alerta, avaliando o vetor de características já calculadas em cada chamada concluída de analyze, inclusive arquivos sem alerta. Não relê arquivos, não altera pontuação de risco, veredito, quarentena ou política de proteção. Contadores medem avaliações de modelo, não arquivos únicos (ZIP e releituras podem gerar chamadas adicionais). Autoteste sintético único na abertura, separado das inferências de arquivo. Mascote SVG/CSS leve na visão geral e Motor e IA: em pé levantando pesos apenas quando o backend indica avaliação em andamento ou aumento real no contador entre amostras; deitado descansando em espera, falha identificada separadamente; texto, contador, última avaliação, versão, sucesso, falhas e autoteste. Amostragem de 2 s nas páginas visíveis; respeita movimento reduzido. Nenhuma animação representa proteção comprovada, aprendizado contínuo ou treino fictício. Aprendizado persistente e proteção residente continuam pendentes (REQ-029/030/031), assim como gates de eficácia e desempenho. Teste integrado exige três avaliações reais em três arquivos benignos sem produzir alerta; regressões anteriores mantidas. CI/visual/físico pendentes. R5 parte da R4 correta de segurança em camadas, sem recurso de câmera. Nenhuma distribuição, contratação ou instalador. Não entregar como aprovado até verificar resultado e pacote.


## ZEUVORYX 3.0.9 LAB — identidade funcional autorizada (24/11/2026)
Titular determinou 3.0.9, não 3.0.8 R5. Novo candidato independente windows-3.0.9-lab, derivado da revisão cumulativa 3.0.8 R5 (a96d1e70dc1ce6350413ea89efce1b95752dc5c8) ainda não aprovada. Preserva painel CPU/RAM/disco/relógio, quarto quadro de armazenamento, segurança em camadas com pontos coloridos (sem câmera), ajuda offline, energia e IA consultiva em cada análise com mascote animado conforme atividade real. Identidade atualizada no motor, UI, atualizador, auditoria (preservado diretório histórico), logs, workflow, links e nomes de artefatos; gates de identidade e regressões existentes mantidos. Nomes internos históricos de arquivos e testes permanecem para rastreabilidade. CI e validação física pendentes; nenhuma afirmação de eficácia, aprendizado contínuo ou proteção residente comprovada. Pacote portátil LAB somente, sem instalador ou release pública; 3.0.8 e 3.0.7 preservadas. Pendências cumulativas continuam vigentes. Descrição pública proposta: ZEUVORYX Antivirus — Experimental Windows 3.0.9 LAB under validation. macOS LAB separate. Complementary to Microsoft Defender. Escrita administrativa About/Topics indisponível no conector; não afirmar alteração real.


## 3.0.9 LAB — alertas, cobertura, falhas e histórico durante varredura (24/11/2026)
Reiteração de EVO-041: alertas e falhas só apareciam no fim; a tela desabilitava exportação durante execução e cobertura aparecia fora do quadro. Novo candidato isolado windows-3.0.9-live-lab, sem interromper CI anterior. Motor publica snapshots incrementais durante varreduras rápida/completa e customizada, com mutex e cópia de novos alertas/erros; contador real, estado parcial, escopo, volume, ignorados e falhas. Interface limita visualização em execução aos últimos 500 alertas e 20 erros; exportação JSON conserva todos os detalhes retidos pelo motor, inclusive limites de erros existentes, com snapshot_at/in_progress/partial; fim/cancelamento mantêm auditoria final. Histórico exibe contagens e exporta relatório salvo autenticado, somente local. Quadro cobertura e falhas reposicionados dentro da visão geral, quebra de linhas e área de detalhes rolável; sem porcentagem inventada. Não confundir itens ignorados com ameaça. Testes 5 ciclos de snapshot, exportação e alertas antes do fim, custom scan e regressões cumulativas. CI/validacao visual, concorrência e impacto físico pendentes; não declarar aprovação. Sem retomada após crash nesta alteração, nem garantia de cobertura integral; REQ-003/012/027/EVO-041 permanecem abertos até validação. Sem publicação ou instalador.


## 3.0.9 LAB — restaurar instalador e instância única (24/11/2026)
Titular observou 3.0.6 e 3.0.8 abertas simultaneamente. Confirmado: pacote 3.0.8 portátil não substitui instalação anterior. Restaurado candidato de instalador Inno Setup gratuito com AppId ZEUVORYX.Desktop.Lab303, pasta anterior, atalhos e dados preservados, sem varredura automática. Mutex por sessão comum às versões futuras, verificação de processo legado de nome ZEUVORYX.exe na mesma sessão, sem finalizar processos à força; nova versão recusa abertura enquanto outra estiver aberta. Versões portáteis antigas não possuem guarda e ainda podem abrir depois da nova; não apagar cópias em Downloads nem prometer controle retroativo. Orientar fechar as versões anteriores. CI deverá baixar artefato histórico 3.0.6 14960924262 com SHA256 conferido, instalar 3.0.6, testar bloqueio de nova instância enquanto antiga está aberta, encerramento voluntário, cinco ciclos de instalação/reinstalação, versão/registro/hash/desinstalador único e preservação de marcador local, bloqueio com 3.0.9 aberta. Somente candidato LAB sem publicação/assinatura automática; testes físicos, dados reais de quarentena/histórico e recuperação pendentes. Não alterar Defender nem desativar SmartScreen. Preservar correções de relatório ao vivo e demais requisitos. Branch windows-3.0.9-install-lab independente, CI anterior preservado. About/Topics administrativos ainda indisponíveis.
