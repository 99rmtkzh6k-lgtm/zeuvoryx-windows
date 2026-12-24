# Matriz cumulativa — 89 correções
Não substitui matriz mestre 26/11. REQ-026 a REQ-041 e REQ-043: U, recuperar texto original individualmente. Nenhum PASS físico. H histórico; V verificado; P planejado; I implementado; T testado; F falha; R regressão; A aprovado; X excluído; U não verificado.
## Cronologia
| ID | Correção e critério de aceitação | Estado | Risco |
|---|---|---|---|
| CRONO-001 | Recuperar matriz mestre e índice; rastrear IDs | P/U | P0 |
| CRONO-002 | Vincular fonte, commit, run, artefato e instalado; provar cadeia | P/U | P0 |
| CRONO-003 | Separar CI isolado, integrado e físico; evidência por aprovação | P/U | P0 |
| CRONO-004 | Reconciliar árvores seletivamente; provar paridade | P/U | P0 |
| CRONO-005 | Preservar artefatos e hashes; testar recuperação | P/U | P0 |
| CRONO-006 | Substituir jogos próprios por Classics externo; nenhum jogo próprio ativo | P/U | P0 |
| CRONO-007 | Scanner complementar; sem driver residente próprio | P/U | P0 |
| CRONO-008 | Sincronizar metadados; verificar pacote e instalado | P/U | P0 |
| CRONO-009 | Limpeza com mapa de dependências; nenhuma correção perdida | P/U | P0 |
| CRONO-010 | Preservar gates; reabrir só por regressão | P/U | P0 |
| CRONO-011 | Incorporar REQ-044/045 e posteriores; nenhum requisito omitido | P/U | P0 |
| CRONO-012 | Reconciliar build físico, EXE, instalador e manifesto SHA256 | P/U | P0 |
## Determinações
| ID | Correção e critério de aceitação | Estado | Risco |
|---|---|---|---|
| DET-001 | Precedência de decisões posteriores | P/U | P0 |
| DET-002 | Classics externo substitui Arcade próprio | P/U | P0 |
| DET-003 | Scanner complementar substitui residente próprio | P/U | P0 |
| DET-004 | Produto integrado com isolamento interno | P/U | P0 |
| DET-005 | Zeus determinístico offline | P/U | P0 |
| DET-006 | Voz adaptativa obrigatória | P/U | P0 |
| DET-007 | Perfis RAM 4/8/16 GB | P/U | P0 |
| DET-008 | Pesquisa online gratuita complementar | P/U | P1 |
| DET-009 | Preservar 12 imagens originais | P/U | P1 |
| DET-010 | Distribuição por canal oficial verificável | P/U | P0 |
| DET-011 | Privacidade e troca de perfil Zeus | P/U | P0 |
| DET-012 | Recuperar gates REQ-044/045 | P/U | P0 |
| DET-013 | Limpeza condicionada a dependências | P/U | P0 |
| DET-014 | Recuperar REQ-026..041/043 individualmente | P/U | P0 |
| DET-015 | Preservar autoria e identidade | P/U | P1 |
| DET-016 | Separar homologação, compilação e implementação | P/U | P0 |

## Scanner — rodada 3
| ID | Item | Classe | Correção cumulativa | Aceitação | Risco |
|---|---|---|---|---|---|
| SCAN-001 | Build48 QuickControlled/CancelActual/QuarantineRoundTrip | H/V/I/T/A | Preservar testes originais; run 50965643943 job 157338506451 PASS 0.03/0.40/0.02s | Repetir escopo controlado, cancelamento real <=2s e restauração SHA256 | P0 |
| SCAN-002 | PR2 archive e concorrência | H/V/I/T | Run 51384092574 job 158761198678: ArchiveEntryLimits, ConcurrentScans, SelfEmbeddedSignaturesNotCritical, ZipScan PASS; preservar limites cumulativos, CRC e cancelamento | ZIP válido, truncado, corrompido, criptografado, aninhado, limites e race | P0 |
| SCAN-003 | PR3 proveniência | H/V/T/U | Run 51389356429 job 158779556879: patch 410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b difere do 770b2974eca7d8a582a9176a99dee1210f9aa9d85ad91b94ab8ef69e34d742e5 informado pelo idealizador; comparar conteúdo e árvores; não assumir equivalência | Manifesto e diff autenticados; aplicar uma vez | P0 |
| SCAN-004 | Cobertura inventário | H/F/U/P | Relato e15782f1: 1157 inventário, 1144 examinados, 13 erros, 14 skipped. 1144+13=1157; soma com skipped=1171. Cobertura nominal 98.8764%, não comprovada; esclarecer interseção, unidade e escopo. Particionar inventário em examinados completos, erros, ignorados, pendentes, sem duplicidade; arquivos internos separados | Fixture com contagem exata, cancelamento e reconciliação por ID; PARTIAL se lacunas | P0 |
| SCAN-005 | Threats null | H/F/U/P | Não converter null em zero; separar findings heurísticos, detecções por motor, confirmação e estado de cobertura | JSON null preservado se desconhecido; zero somente quando motor concluiu e contabilizou | P0 |
| SCAN-006 | ClamAV pending | H/F/U/P | Estado terminal completed/error/cancelled/timeout/unavailable/not_requested; saída e código do motor, versão e assinaturas; sem pending após encerramento; ClamAV opcional conforme configuração | Fixtures benigno/EICAR autorizado, ausência, timeout e erro; relatório independente | P0 |
| SCAN-007 | Defender 1116/1117 | H/U/P | Eventos 23/12 anteriores à instalação relatada 24/12 não provam origem; correlacionar XML, RecordID, UTC, DetectionID, caminho, processo, ameaça, ação, hash quando disponível; não desativar proteção | Exportação EVTX/XML e correlação verificável; declarar inconclusivo se faltar evidência | P0 |
| SCAN-008 | Quarentena | H/V/T/A/P | Consentimento, identidade do arquivo, SHA256, armazenamento restrito, operação transacional, sem sobrescrever restauração, tratar links e mudanças concorrentes | Roundtrip Unicode/longo, colisão, acesso negado, alteração entre análise e ação, falha de disco | P0 |
| SCAN-009 | Cancelamento | H/V/T/A/P | Context Go, filas limitadas, cancelar leitura e subprocessos próprios, fechar handles, estado terminal; não prometer cancelar Defender externo | Medir clique até cessar trabalho próprio <=2s no cenário controlado; sem novos trabalhos após cancelamento | P0 |
| SCAN-010 | Isolamento auxiliares | H/U/P | Falha WebView2/Zeus/Classics/áudio não interrompe scanner; comunicação limitada e recuperação; sem matar processos alheios | Injetar falha durante scan, recuperar UI, relatório íntegro, sem órfãos próprios | P0 |
| SCAN-011 | Bloqueados/longos/Unicode | H/U/P | APIs Unicode Windows, caminhos longos conforme suporte, sem elevar ou contornar ACL; motivo por arquivo; reparse points sem ciclos | Fixtures acesso negado, sharing violation, >260 caracteres quando suportado, nomes Unicode, links e ciclos | P0 |
| SCAN-012 | Compactado/corrompido | V/T/P | Preservar PR2; não extrair caminhos inseguros; limites por entrada, total, profundidade e quantidade; conteúdo não examinado não limpo | CRC inválido, tamanho falso, arquivo truncado, senha, limite, cancelamento | P0 |
| SCAN-013 | Memória/concorrência | V/T/P | Pool limitado, orçamento global, fila de progresso coalescida sem perder estado final; M<=base+W*(B+H)+Q*E+auxiliares como modelo, medir RSS/commit/heap separados | Stress 4/8/16GB, race, filas cheias, estabilidade, sem crescimento ilimitado | P0 |
| SCAN-014 | Relatórios por motor | H/A/U/P | ZEUVORYX, Defender, ClamAV independentes: escopo, estado, horários, versão, assinaturas, contagens, erros, cobertura e proveniência; não somar detecções duplicadas como arquivos únicos | JSON/schema e UI/export coerentes, motor ausente/pendente/falha/cancelado e zero real | P0 |


## Zeus — rodada 4
| ID | Item | Classe | Correção cumulativa | Aceitação isolada | Aceitação física | Risco |
|---|---|---|---|---|---|---|
| ZEUS-001 | P0.1 ferramentas | V/I/T/U | Preservar relógio local, snapshots e bridges; CPU/RAM/disco hoje condicionados a PT; ampliar PT/EN/ES; Windows, rede, Defender e ClamAV vivos ainda U | Mocks válidos/ausentes/malformados nos 3 idiomas | Comparar relógio, CPU/RAM/disco, Windows, áudio, scanner, Defender, ClamAV e rede com observações locais | P0 |
| ZEUS-002 | Multi-intenção | V/I/T/P | Preservar roteador e deduplicação; segmentação atual principalmente PT; não perder intenções nem restrições negativas | Perguntas compostas PT/EN/ES, ordem e negação | Perguntas compostas offline com ferramentas reais | P0 |
| ZEUS-003 | Validador anti-invenção | V/I/T/P | Preservar snapshots tipados e frescor; validar CPU 0..100, RAM/disco disponível<=total, números finitos, timestamps, origem; null não vira zero | Dados falsos, stale, NaN, limites e ausência | Comparar respostas com dados reais e relatórios SCAN | P0 |
| ZEUS-004 | Perfis RAM | A/P/U | ECO 4GB sem Qwen, Vosk sob demanda/SAPI curta; 8GB Qwen2.5 0.5B Q4_K_M; 16GB+ 1.5B Q4, Vosk disponível por ação; SAPI/Piper; pressão de memória rebaixa perfil sem sacrificar voz | Seleção por RAM e orçamento, falha e fallback | 4/8/16GB com scanner e mídia, medir RSS/commit/latência | P0 |
| ZEUS-005 | Qwen e runtime | A/P/U/V | Qwen2.5 Instruct 0.5B/1.5B Apache-2.0 nas fichas oficiais; fixar GGUF Q4_K_M, revisão, SHA256, licença e runtime llama.cpp; não confundir prova Qwen3 com Qwen2.5 | Manifesto, integridade, respostas PT/EN/ES, timeout | Inferência offline em 8/16GB sem prejudicar scanner | P0 |
| ZEUS-006 | Voz original A1 | H/A/U/P | Preservar áudio feminino aprovado 14s, identificar arquivo e hash, não recriar; reprodução no EXE | Integridade, duração, fila e cancelamento | Ouvir áudio original no EXE e validar com idealizador | P0 |
| ZEUS-007 | Voz PT/EN/ES | V/I/T/A/P | Web Speech API observada, não comprova SAPI direto; selecionar voz local por idioma, fallback explícito, não perder resposta por fila ocupada; mídia usa balão | Mocks de voz, fila, idioma, ausência, interrupção | Ouvir PT/EN/ES, sem pausas indevidas, fechar sem áudio residual | P0 |
| ZEUS-008 | Vosk/SAPI/Piper | A/P/U | Vosk STT sob demanda; SAPI TTS Windows; Piper opcional, licença depende da versão e modelo de voz, não presumir MIT para fork GPL; SBOM e avisos | Adaptadores, falha e licença de cada artefato | Reconhecimento e síntese offline, ausência de voz instalada | P0 |
| ZEUS-009 | Microfone | A/P/U | Somente ação explícita, indicador ativo, parar captura ao terminar/trocar perfil/sair; nenhuma escuta passiva | Permissão negada, cancelar e revogar | Verificar indicador Windows e ausência de captura em repouso | P0 |
| ZEUS-010 | Memória e perfil | V/I/T/A/P | Preservar nome/preferências sanitizados, consentimento, confirmação de identidade, histórico por perfil; SQLite FTS5 proposto não comprovado; persistência mínima | Reabrir, corrupção, isolamento A/B | Trocar usuário, reiniciar, verificar arquivos e consentimento | P0 |
| ZEUS-011 | Privacidade e troca | V/I/T/A/P | Preservar epoch que descarta respostas tardias, limpar rascunho/transcrição/fontes/guia/voz; exclusão real ou erro explícito; não enviar caminhos/segredos | Troca durante leitura/voz, falha de exclusão | Perfis distintos e inspeção de armazenamento/rede | P0 |
| ZEUS-012 | Online gratuito | A/P/U | Fontes públicas licenciadas, URL/data, timeout, sem API paga obrigatória, sem enviar dados locais sem consentimento; conteúdo externo não autoriza ações | Fonte indisponível, conteúdo hostil, resposta sem fonte | Consulta real autorizada, desconexão e reconexão | P1 |
| ZEUS-013 | Offline primeiro | V/I/T/A/P | FAQ local e ferramentas determinísticas independentes de LLM/rede; distinguir observado/documentado/desconhecido | Rede bloqueada, perguntas múltiplas | Sem internet e sem LLM, perguntas reais e scanner ativo | P0 |
| ZEUS-014 | Falhas LLM/voz/WebView2 | V/F/A/P/U | Run 51158813002 falha geral, controle compilado; preservar scanner e estado, recuperar UI, timeout e texto; A1/E2/E3 abertos | Injeção de falha, filas, cancelamento | Queda WebView2 durante scan, sem voz instalada, LLM morto, sem órfãos próprios | P0 |
| ZEUS-015 | Ações sensíveis | V/I/T/A/P | LLM apenas propõe; confirmação humana vinculada a ação/alvo, validar no backend, sem exclusão automática ou desativação de proteção | Negação, prompt injection, confirmação expirada/reutilizada | Cancelar diálogo e verificar nenhuma alteração; operação autorizada controlada | P0 |
| ZEUS-016 | Guia e alertas | V/I/T/A/P | Preservar REQ-045, P0/P1, distinguir SmartScreen/malware, não inventar detecção, um destaque, sem clique automático | Regressões guia e snapshots | EXE WebView2 com guia visível e scanner independente | P0 |


## Classics e Galeria — rodada 5
| ID | Item | Classe | Correção cumulativa | Aceitação isolada | Aceitação física | Risco |
|---|---|---|---|---|---|---|
| CLASS-001 | Sala frontal dia/noite | V/I/A/P | Preservar room-frontal.webp, iluminação .night e identidade mitológica; validar composição 70/30, CSS 58% largura TV e 38% console não prova proporção | Layout, épocas, iluminação e responsividade | Aprovação visual no EXE | P1 |
| CLASS-002 | Consoles e TV por época | V/I/A/P/U | Preservar 11 estações Atari 1977 a PS5 2020; imagens atuais não comprovam modelos 3D; TV frontal e console correto | 11 estações, ativos e associação | Troca visual e desempenho no EXE | P1 |
| CLASS-003 | Catálogo 100 | V/I/T/A | Contagem estática 100 IDs/títulos únicos, 71 YouTube/29 Steam tipos de prévia, 100 fatos com ano/plataforma/fonte; preservar catálogo e distinguir acesso externo | Comparar catálogo original por ID/título/ano/plataforma/URL | Conferir acesso legítimo e conteúdo real | P1 |
| CLASS-004 | Links compartilhados | V/U/P | Street Fighter Alpha 2/Super Street Fighter II; Duke Nukem/Duke Nukem II; Heretic/Hexen compartilham prévia; confirmar coletânea ou corrigir link sem trocar título | Validar URL e correspondência, sem inventar | Conferir conteúdo dos três pares | P1 |
| CLASS-005 | Pesquisa filtros favoritos paginação | V/I/P | Preservar app.js, PAGE_SIZE=12, 9 páginas (8x12+4), persistência e isolamento por perfil | Pesquisa acentos, filtros, favoritos e contagem | Reabrir, trocar idioma/perfil | P1 |
| CLASS-006 | YouTube Play Next | V/I/P | Preservar navegação e links externos autorizados, não prometer jogo completo gratuito quando demo/shareware/pago | Seleção e ciclo, links válidos | Abrir vídeo e jogo externo por intenção | P1 |
| CLASS-007 | Um vídeo tela cheia retorno | V/I/T/A/P/U | Preservar exclusão mútua de iframes e não reiniciar automaticamente; tela cheia e retorno físico U | Contar iframes, transições e falha | Tela cheia/retorno sem duplicação | P0 |
| CLASS-008 | Foco saída Steam Battle.net | V/I/T/A/P | Preservar pauseForAway, remoção iframe, stop antes de saída externa; sem narração de fundo | Seis regressões tunnel-focus.test.cjs | Alternar foco, minimizar, abrir Steam/Battle.net, retornar | P0 |
| CLASS-009 | Voz repetição órfãos | V/I/T/A/P | Coordenar propriedade áudio Zeus/Classics, cancelar fila, evitar repetição e pausas indevidas; não matar processos alheios | Fila, interrupção e troca de sala | Ouvir voz e verificar encerramento sem órfãos próprios | P0 |
| CLASS-010 | Zeus humanoide historiador | V/I/A/P/U | Preservar rig HTML/CSS, 100 fichas; 3D real não comprovado; maior articulado e interativo sem inventar fatos | Animação, fichas PT/EN/ES e redução movimento | Aprovação visual/voz e consumo | P1 |
| CLASS-011 | Offline e isolamento | V/I/A/P/U | Catálogo local sem rede, aviso mídia externa indisponível, scanner independente | Rede indisponível e falha de mídia | Scan ativo com sala offline e falha WebView2 | P0 |
| CLASS-012 | Galeria 12 originais | H/V/I/A | 12 blobs idênticos entre 3ac5b76e4e0645a7262603215e6f8e572b8c15a4 e bf633fe1a640174ece4e3872fde3bcd54adf59a4; não recriar; SHA256 independente pendente | Manifesto JPEG, IDs e SHA256 | Conferir 12 imagens no pacote instalado | P0 |
| CLASS-013 | Galeria catálogo ampliar salvar | V/I/P | Preservar catálogo PT/EN/ES, diálogo ampliar/próxima/salvar JPEG local, CSP e ausência rede/polling | Smoke catálogo, JPEG e segurança caminho | Abrir ampliar salvar e conferir hash | P1 |
| CLASS-014 | Protetor tela e expansão | A/P/U | Papel de parede manual documentado não equivale protetor de tela; oferecer integração autorizada sem mudar Windows automaticamente; 88 futuras congeladas | Contador 12, extensão até 100 sem duplicar | Configuração voluntária e reversível | P1 |
| CLASS-015 | Licenças e exclusões | H/A/X/U/P | Sem ROM, DRM bypass, Godot, jogo próprio, ORION ativo; verificar licenças de imagens, modelos 3D, áudio, links e termos; metadados domínio público não bastam | Inventário ativos/licenças e ausência módulos excluídos | Pacote sem ativos não autorizados, acesso externo legítimo | P0 |

## Interface e identidade — rodada 6
| ID | Item | Classe | Correção cumulativa | Aceitação isolada | Aceitação física | Risco |
|---|---|---|---|---|---|---|
| UI-001 | Guia REQ-045 | H/A/P/U | Recuperar .zGuideTarget única, cor computada rgb(35,183,123), bounding box não vazio, visibilidade e readyState; sem clique automático; evidência histórica P0/P1 não equivale a integração atual | DOM: zero/um alvo, cor, viewport, ocultação e troca de etapa | EXE WebView2, escala DPI e guia durante scan | P0 |
| UI-002 | Central Segurança métricas reais | H/V/I/P/U | CENTRAL_SEGURANCA_318.md documenta run 45853385995; separar observado, atenção, indisponível e informação; nunca inventar contagem ou status | Mocks ausentes, inválidos, atrasados; comparar fonte e unidade | Comparar Defender, Firewall e métricas locais com Windows; sem desativar proteção | P0 |
| UI-003 | Central Segurança permissões | H/V/I/P/U | qa/security-center/test_contracts.ps1 contém mocks; confirmação vinculada à ação, elevação somente quando necessária, reconsulta e erro explícito; preservar políticas gerenciadas | Negação, idempotência, falha e política gerenciada | Usuário padrão/admin, negar UAC e verificar ausência de alteração | P0 |
| UI-004 | Controle familiar privacidade | H/V/I/P/U | familygate/policy.go contém política, salt/hash e revisão parental; recuperar family_core.py se aplicável sem restaurar jogos; dados mínimos locais, sem vigilância oculta | PIN incorreto, corrupção, troca de perfil e ausência de rede | Permissões de usuário, isolamento e revogação; não alegar filtro global sem prova | P0 |
| UI-005 | Controle familiar autorização | V/I/P/U | Ativação voluntária, autorização parental para mudanças, falha segura e indicação clara de escopo; não alterar políticas Windows sem consentimento | Tentativas sem autorização, persistência e desligamento autorizado | Ativar/desativar e verificar acesso permitido/bloqueado no escopo real | P0 |
| UI-006 | Ícone oficial e arte original | H/A/P/U | Recuperar ativo original aprovado e proveniência/hash; não inventar logo nem usar genérico; conferir licenças e tamanhos ICO | Manifesto de ativos, hash, dimensões e transparência | Comparar visual com original aprovado em DPI variados | P1 |
| UI-007 | Ícone EXE e instalador | A/P/U | Embutir recurso ICO oficial no PE e pacote; verificar recurso e assinatura após build futura; sem alterar binário nesta rodada | Inspecionar recursos PE e metadados do instalador | Explorer, propriedades, instalação e desinstalação | P1 |
| UI-008 | Ícone atalho janela tarefa Iniciar | A/P/U | Mesmo ativo aprovado em atalhos, janela, barra de tarefas e Iniciar; identidade consistente sem ícone genérico | Inspecionar propriedades de atalhos e configuração da janela | Abrir, fixar, alternar janela, reinstalar e verificar todos os locais | P1 |
| UI-009 | VERSIONINFO | A/P/U | ProductName ZEUVORYX SHIELD conforme identidade aprovada; FileVersion/ProductVersion sincronizados com versão real; autoria Leonardo Alexandre Botelho sem inventar empresa ou certificado | Inspecionar recurso PE, comparar versão e strings | Propriedades do EXE e pacote instalado; versão coerente | P1 |
| UI-010 | Manifesto Windows | A/P/U | Manifesto explícito conforme arquitetura, compatibilidade, DPI e requestedExecutionLevel mínimo; não elevar scanner inteiro sem necessidade; preservar SmartScreen/Defender | Validar XML, recursos e política de elevação | Usuário padrão, UAC, escalas DPI e Windows suportados | P0 |
| UI-011 | AppUserModelID e cache | A/P/U | Identidade estável e coerente entre janela/atalhos; distinguir LAB e produção quando necessário; atualização legítima de ícones sem apagar cache global ou matar Explorer | Comparar AppUserModelID e atalhos; teste de atualização | Fixar, atualizar, reiniciar sessão e verificar agrupamento/ícones | P1 |
| UI-012 | i18n PT/EN/ES | V/I/P/U | locales/ui.tsv observado; revisar strings dinâmicas, erros, guia, Zeus, Classics, galeria, família e relatórios; sem mistura, fallback explícito | Cobertura chaves, placeholders, plurais, Unicode e troca durante operação | Percorrer telas e alertas nos três idiomas, inclusive offline | P1 |
| UI-013 | Identidade e autoria | H/A/P/U | Preservar Leonardo Alexandre Botelho, ZEUVORYX SHIELD e classificação scanner complementar; não restaurar ORION nem inventar logotipo ou certificação Microsoft | Busca de nomes ativos, versão e créditos; separar histórico | Sobre, instalador, relatórios e propriedades coerentes | P1 |
| UI-014 | Acessibilidade e foco | A/P/U | Teclado, foco visível, ordem lógica, rótulos acessíveis, contraste, zoom/DPI e movimento reduzido; preservar foco do guia e scanner | Tab/Shift+Tab, Escape, diálogos, leitor e contraste | Narrador Windows, teclado, DPI 100/150/200% e alto contraste | P1 |
| UI-015 | Tela cheia e retorno | H/A/P/U | Preservar foco e estado ao entrar/sair, não duplicar mídia nem reiniciar voz; scanner independente | Escape, perda de foco, retorno e falha WebView2 | Tela cheia, Alt+Tab, múltiplos monitores e scan ativo | P0 |
| UI-016 | Instância única | H/V/I/P/U | single_instance309_windows.go usa mutex Local e enumeração de processo por sessão; nome Lab303 histórico; validar identidade atual e evitar bloquear executável alheio por nome; liberar recursos próprios | Abertura concorrente, erro mutex, encerramento e teste por sessão | Duplo clique, segunda abertura, usuário distinto, crash e reabertura | P0 |
