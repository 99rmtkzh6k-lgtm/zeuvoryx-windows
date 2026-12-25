# Etapa 00 — recuperação de evidências — 24/12/2026

PARCIAL, não encerra etapa 00. ZIP fonte 15701313 bytes SHA256 ded3afff747ba080eefd1190cfc5f730fec98021b820e6232f937e32aeef0ac4; ZIP evidências 742195 bytes SHA256 2c0f707c29a127d6ae6ce5ff5b4ebee4c3ace2e9c6e1e65aac7c17cf0530e853. Ambos recuperados da biblioteca e unzip -t sem erros. 434 arquivos generated/ comparados por SHA256 com VERIFIED_SHA256.txt: 434 iguais, zero ausentes/extras. ZIP inclui ainda CANDIDATE_SHA256.txt e HIDDEN_FILES.txt. Isso autentica a cópia gerada contra manifesto histórico, não equivalência com árvore Git.
Patch final, final(1), final(2) recuperados: cada 13738 bytes SHA256 410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b; blob Git recalculado da052b4514140382ab1abc48acedd8eff5c700dd coincide com referência remota. Patch anterior ZEUVORYX-PR2.patch 7787 bytes SHA256 fac4e9f53ebaaaf75906359da4b78dbf3197a035a12c1e5fae38afbb14b738fe. Nenhum dos quatro corresponde a 770b2974eca7d8a582a9176a99dee1210f9aa9d85ad91b94ab8ef69e34d742e5. Equivalência com 770b U; não aplicar.
Busca por nomes de arquivos gerados godot, 2048, robozinho, gamewindow, games314, orion, orbes: zero. Não prova ausência de código ativo por conteúdo. Probe histórico VERSIONINFO 3.0.27.0, Leonardo A Botelho, ZEUVORYX.exe; não prova EXE instalado.
37 conflitos e 17 recuperações ainda sem decisão semântica individual; nenhuma recuperação autorizada ou executada. Comparação Git vs gerado por caminho pendente. Não promover etapa 01.
## Lacunas explícitas remanescentes
| ID | Risco original | Requisito | Estado |
|---|---|---|---|
| CRONO-001 | P0 | Recuperar matriz mestre e índice; rastrear IDs | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-002 | P0 | Vincular fonte, commit, run, artefato e instalado; provar cadeia | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-003 | P0 | Separar CI isolado, integrado e físico; evidência por aprovação | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-004 | P0 | Reconciliar árvores seletivamente; provar paridade | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-005 | P0 | Preservar artefatos e hashes; testar recuperação | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-008 | P0 | Sincronizar metadados; verificar pacote e instalado | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-009 | P0 | Limpeza com mapa de dependências; nenhuma correção perdida | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-010 | P0 | Preservar gates; reabrir só por regressão | U — lacuna de rastreabilidade, não ausência comprovada |
| CRONO-011 | P0 | Incorporar REQ-044/045 e posteriores; nenhum requisito omitido | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-001 | P0 | Precedência de decisões posteriores | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-004 | P0 | Produto integrado com isolamento interno | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-007 | P0 | Perfis RAM 4/8/16 GB | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-008 | P1 | Pesquisa online gratuita complementar | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-009 | P1 | Preservar 12 imagens originais | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-010 | P0 | Distribuição por canal oficial verificável | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-012 | P0 | Recuperar gates REQ-044/045 | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-013 | P0 | Limpeza condicionada a dependências | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-014 | P0 | Recuperar REQ-026..041/043 individualmente | U — lacuna de rastreabilidade, não ausência comprovada |
| DET-015 | P1 | Preservar autoria e identidade | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-002 | P0 | PR2 archive e concorrência | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-003 | P0 | PR3 proveniência | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-004 | P0 | Cobertura inventário | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-007 | P0 | Defender 1116/1117 | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-010 | P0 | Isolamento auxiliares | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-011 | P0 | Bloqueados/longos/Unicode | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-012 | P0 | Compactado/corrompido | U — lacuna de rastreabilidade, não ausência comprovada |
| SCAN-013 | P0 | Memória/concorrência | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-001 | P0 | P0.1 ferramentas | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-002 | P0 | Multi-intenção | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-003 | P0 | Validador anti-invenção | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-004 | P0 | Perfis RAM | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-005 | P0 | Qwen e runtime | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-008 | P0 | Vosk/SAPI/Piper | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-009 | P0 | Microfone | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-010 | P0 | Memória e perfil | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-011 | P0 | Privacidade e troca | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-012 | P1 | Online gratuito | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-013 | P0 | Offline primeiro | U — lacuna de rastreabilidade, não ausência comprovada |
| ZEUS-015 | P0 | Ações sensíveis | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-001 | P1 | Sala frontal dia/noite | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-004 | P1 | Links compartilhados | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-005 | P1 | Pesquisa filtros favoritos paginação | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-006 | P1 | YouTube Play Next | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-007 | P0 | Um vídeo tela cheia retorno | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-008 | P0 | Foco saída Steam Battle.net | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-011 | P0 | Offline e isolamento | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-014 | P1 | Protetor tela e expansão | U — lacuna de rastreabilidade, não ausência comprovada |
| CLASS-015 | P0 | Licenças e exclusões | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-003 | P0 | Central Segurança permissões | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-006 | P1 | Ícone oficial e arte original | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-007 | P1 | Ícone EXE e instalador | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-008 | P1 | Ícone atalho janela tarefa Iniciar | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-009 | P1 | VERSIONINFO | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-010 | P0 | Manifesto Windows | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-011 | P1 | AppUserModelID e cache | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-012 | P1 | i18n PT/EN/ES | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-013 | P1 | Identidade e autoria | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-014 | P1 | Acessibilidade e foco | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-015 | P0 | Tela cheia e retorno | U — lacuna de rastreabilidade, não ausência comprovada |
| UI-016 | P0 | Instância única | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-001 | P1 | Recursos Win32 e VERSIONINFO | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-002 | P0 | Manifesto Win32 | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-003 | P0 | WebView2 recuperação | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-004 | P0 | WebView2 encerramento | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-005 | P0 | Defender 1116/1117 | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-006 | P0 | ASR | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-007 | P0 | SmartScreen reputação | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-008 | P0 | Authenticode SignTool timestamp | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-009 | P1 | MSI identidade | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-010 | P1 | MSIX identidade | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-011 | P0 | Privilégio mínimo | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-012 | P0 | Job Objects | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-013 | P1 | WER | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-014 | P1 | ETW | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-015 | P0 | Central Segurança Windows | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-016 | P0 | Bearfoos A/B | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-017 | P0 | WDSI submissão | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-018 | P0 | Erro 225 | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-019 | P0 | PowerShell e comando codificado | U — lacuna de rastreabilidade, não ausência comprovada |
| MS-020 | P0 | Proteções e distribuição limpa | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-003 | P0 | Dependências e SBOM | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-005 | P0 | WebView2 ciclo de vida | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-006 | P0 | Processos e Job Objects | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-007 | P0 | Concorrência e filas | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-008 | P0 | Orçamento global memória | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-009 | P0 | Perfil 4GB ECO | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-010 | P0 | Perfil 8GB Equilíbrio | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-011 | P0 | Perfil 16GB+ Completo | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-012 | P1 | CPU e RAM repouso/scan | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-013 | P1 | Abertura e fechamento | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-015 | P0 | Handles threads processos | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-016 | P1 | IO e rede | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-017 | P0 | Histórico 3.0.5 queda 24s | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-019 | P0 | Matriz isolamento incremental | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-020 | P0 | Método e hardware | U — lacuna de rastreabilidade, não ausência comprovada |
| ARCH-021 | P0 | Gates e regressão | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-001 | P0 | Cadeia autenticada | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-004 | P0 | SBOM e dependências | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-005 | P0 | Manifesto e gate de presença | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-008 | P0 | Modelo por perfil | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-015 | P0 | Ícones VERSIONINFO manifesto | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-016 | P0 | PT/EN/ES | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-018 | P0 | Instalação e reinstalação | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-019 | P0 | Atualização e desinstalação | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-020 | P0 | Instância única | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-021 | P0 | Assinatura e liberação | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-022 | P0 | Artefatos e expiração | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-023 | P0 | Regressão PR2/PR3 | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-024 | P0 | Divergência árvores 506/224 | U — lacuna de rastreabilidade, não ausência comprovada |
| BUILD-025 | P0 | Gate regressão integrada | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-001 | P0 | REQ-026 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-002 | P0 | REQ-027 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-003 | P0 | REQ-028 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-004 | P0 | REQ-029 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-005 | P0 | REQ-030 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-006 | P0 | REQ-031 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-007 | P0 | REQ-032 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-008 | P0 | REQ-033 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-009 | P0 | REQ-034 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-010 | P0 | REQ-035 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-011 | P0 | REQ-036 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-012 | P0 | REQ-037 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-013 | P0 | REQ-038 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-014 | P0 | REQ-039 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-015 | P0 | REQ-040 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-016 | P0 | REQ-041 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-017 | P1 | REQ-043 recuperado | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-018 | P0 | Árvores 506/224 e patches | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-020 | P0 | Defender 23/12 e Bearfoos | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-024 | P0 | Precedência e exclusões | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-025 | P0 | Lacunas adicionais matriz mestre | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-026 | P0 | Evidência e classificação | U — lacuna de rastreabilidade, não ausência comprovada |
| ADV-027 | P0 | Travamentos e isolamento | U — lacuna de rastreabilidade, não ausência comprovada |
