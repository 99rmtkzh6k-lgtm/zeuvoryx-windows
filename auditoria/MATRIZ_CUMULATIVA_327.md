# Matriz cumulativa — 42 correções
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
