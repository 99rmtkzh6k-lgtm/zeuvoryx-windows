# ZEUVORYX SHIELD • Itens 9 e 10 • 27/12/2026

## Retomada

Candidato congelado em 100012d892c7bb5a937b058de200cb7922cfeef6, branch lab-327-execucao-pa-pd. Laboratório exclusivo lab-327-inventario-09-10-100012d. Último código corrigido e testado em 2f6261f48383fe27e0a2fb6f0432620a28ab9f1a. P-A fechado, cadeado ativo, P-B não iniciado, sem EXE final e sem promoção. Item 4 aceito com exceção documental, PA2-LOG-01 preservado nos limites já aceitos. Redirecionamento intermediário e cauda truncada ficam na matriz futura.

**Não repetir as provas abaixo.** Os anexos nesta pasta contêm apenas dados de auditoria. Não incluem código executável, imagens ou conteúdo musical. Os números das execuções podem ser abertos em [Actions](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions).

## Item 9 • causa e localização

A execução 52174021491 registrou 102 referências remotas, 1.602 commits, 3.773 blobs e 814 arquivos do candidato. A reconstrução pelas mudanças de cada primeiro pai coincidiu integralmente com a árvore do candidato. As fotografias são anteriores às alterações do laboratório. O índice auxiliar de 52174909748 alcançou 3.783 blobs. O recorte é o histórico alcançável, sem objetos já apagados e inacessíveis.

O índice de 1.290 nomes de símbolos e marcadores em extensões de código e scripts encontrou 952 no candidato, 63 retirados na linha de primeiro pai e 275 somente fora dela. Esses números medem nomes, sem equivalência com quantidade de funcionalidades. Arquivos de laboratório podem não entrar no produto. Nomes genéricos, referências em teste, documentação e YAML não comprovam implementação. A ausência de texto em conteúdo compactado ou opaco é inconclusiva.

| Componente | Localização e causa | Resultado |
|---|---|---|
| Robô articulado AS01C | assistant_lab/robot3d.js e quatro arquivos de integração e teste, origem 9e0c89aa no ramo de experiência | Nunca incorporados na linha direta. Recuperados em 0b49c81f. A execução 52174277804 provou no Edge retrato original e 11 sólidos articulados simultâneos, estados, cancelamento e tela estreita. Não prova dois robôs 3D autônomos. |
| Scanner e quarentena | engine/scanner.go e engine/quarantine.go. Testes build48_windows_test.go em 344eccd0 e cef2bba1, fora da linha direta | Testes recuperados em e4e33541. QuickControlled, CancelActual e QuarantineRoundTrip passaram. |
| Publicação JSON | reportfile315.go, validateReportJSON315 no ramo de 25ddaf54 | Sem commit de remoção na linha direta. Marcador real no EXE 3.0.26. Recuperação 8a0679dd preservou HTML e recibos. |
| Cancelamento auxiliar | scopeprogress/await.go em 5535cb9e e lab/parallel314_windows.go.txt em 51a9501d | Marcador real no 3.0.26. Recuperação 8a0679dd no coordenador e no modelo de geração. Esperas do inventário, comportamento e Windows. |
| Sala, guia e galeria | lab/nova-sala e ClassicsRoom no recibo de composição | 100 entradas. Dos 51 arquivos da sala, 27 idênticos ao Git e 24 textos com conversão LF para CRLF reproduzida por SHA-256. As 12 imagens coincidem entre 3.0.26, patrimônio, candidato e composição. |
| Defender, ClamAV, vídeo e relatórios | defender_ops.go, clam_windows.go, desktop_windows.go, reportfile315.go | Localizados. Presença de integração e recibos não comprova execução integral de cada motor. |
| Zeus, memória, voz e inferência | zeuscore/open_memory_windows.go, zeuscore/runtime_supervisor.go, assistant_lab/zeus_voice_windows.go.txt, zeus_stt_service_windows.go | ZeusSTT e llama-server constam da composição. Funcionamento físico do microfone e qualidade de fala não foram reavaliados. |
| Limpeza e recuperação | maintenance_pa2_windows.go, desktop_recovery_policy_windows.go e desktop_recovery_windows.go | Fontes localizadas. Permanecem os limites da matriz futura. |
| Trilha mitológica | Nenhum caminho Git com extensão WAV, MP3, OGG, M4A, OPUS ou FLAC no histórico examinado. tocarMusica aparece em jogos antigos fora da linha direta, inclusive 53377b8d e 559387d2. | Não foi possível atribuir a esses trechos a identidade da faixa aprovada. Sem restauração por semelhança. |

Dos 63 nomes retirados, 54 estão em eba6ccd7, troca do Arcade. Três funções antigas de jogos saíram em 3ff53bfd, duas de navegação familiar em 97169676 e openYouTubeVerify314 em f136526a. Permanecem familygate e a verificação de vídeo. publishLive duplicado saiu em ea1bfbb1, permanecendo engine/live_report309.go. sigResult314 saiu em 56e0ee2c na revisão do encerramento de assinaturas. A classe de teste ZvxAS01NativeControl mudou em 9ee65558. Não reintroduzir itens excluídos ou sondas superadas.

## Falhas adicionais e validação Windows

| Falha | Evidência antes e correção em laboratório | Prova |
|---|---|---|
| Resultado pronto descartado no limite do temporizador | A versão anterior perdeu valor pronto. e7858af6 faz leitura imediata não bloqueante ao expirar. | 52175793615 reproduziu a falha anterior e passou no código corrigido. |
| Raiz de unidade com separador final escapava da comparação de sobreposição | A comparação falhou entre raiz e subdiretório. e7858af6 corrige o prefixo. | Mesma execução, incluindo contraprovas com vizinhos e unidades diferentes. Não cobre redirecionamento. |
| JSON com UTF-8 inválido era publicado e aceito na caixa de texto | 52176141485 reproduziu a aceitação. 2f6261f4 valida os bytes antes de publicar e exibir. | 52176289062 recusou o inválido sem resíduo e preservou caracteres válidos. |
| JSON com 10.001 níveis era gravado mesmo sendo incompatível com o leitor | Mesma prova anterior. 2f6261f4 alinhou o limite de publicação. | 52176289062 recusou 10.001 e preservou 10.000 níveis. |

A execução 52174446849 falhou antes da preparação canônica. A sequência corrigida passou em 52174628695. Em 52176289062 passaram os testes específicos, os três Build48, os testes selecionados LAB327 e a suíte go test ./... na árvore preparada. CancelActual levou 0,21 s nesse teste. Resultado de laboratório, sem homologação instalada.

## Item 10 • identidade e assinatura

O catálogo de corte contém 976 registros. A execução 52175085727 leu 721 arquivos compactados pequenos e amostras. A execução 52174909748 verificou 254 outros pacotes. O registro restante é o inventário 18001871797, validado separadamente. Os hashes dos ZIPs foram separados dos hashes internos. As leituras Windows utilizaram Get-AuthenticodeSignature em cópias isoladas e SHA-256 antes e depois. Somando o Git e os pacotes, 972 hashes distintos receberam classificação nativa, 409 Valid e 563 NotSigned. Entre os EXEs cujo nome contém ZEUVORYX, incluindo instaladores, 269 hashes distintos ficaram NotSigned. Esse estado não determina se o arquivo é seguro.

| Artefato e origem | Arquivo e SHA-256 | Assinatura |
|---|---|---|
| 17589037832 • 7693eef6 | ZEUVORYX.exe • 4313a6ac582235f87fb182e2d44816cedc72313df5f906e41c0a2a2ea326b456 | NotSigned |
| 17937079412 • 99666623 | ZEUVORYX-3.0.27-LAB.exe • 1c436ad96a0b0522674a0c8a1023c6effe987fa97703123df57172a3f88dc854 | NotSigned |
| 17944158520 • fb04738b | ZEUVORYX-3.0.27-LAB.exe • 021e8fcad59b9a8855195d8672bb1852b47cf2fbfabfa4592f53eaae31f133ca | NotSigned |
| Recibo 17987886447 • 100012d8 | ZEUVORYX-3.0.27-LAB.exe • 4a4a330ae9534f64cc11757c63984ea234e155a6dd145670cdd7fc0b5f8f826e | Sem binário exportado. Assinatura não verificável. |

O identificador 7693eef6 é de commit. O ZIP 3.0.26 tem SHA-256 a2523c846814810c77a711fd7b2c2d5b00235592a81e872754eb6d3f4665a404. O recibo 52138028080 aponta 021e8fca como EXE anterior e 4a4a330a como candidato de 21.086.720 bytes. A composição de 567 arquivos contém 463 DLLs e EXEs. Para 408 há bytes de mesmo hash com assinatura válida, 30 sem assinatura e 25 sem correspondência verificável. Sem transferência de resultado entre versões.

## Como consultar os anexos

- git.zip contém mapa por marcador, linhagem, eventos por commit e arquivo, fontes, sala, imagens, referências e histórico bruto. Colunas separadas por ponto e vírgula. A linhagem considera arquivos de código e scripts, excluindo caminhos de teste, terceiros e workflows. O mapa bruto inclui documentação.
- objetos.zip contém os marcadores com codificação e posição em bytes, os símbolos extraídos, os controles históricos e assinaturas do Git. Nos registros objects e links, a chave inicial é o blob. Cruzar com fontes.csv. Os termos são pistas e podem se sobrepor.
- identidades.zip contém os recibos da composição, o catálogo, o cruzamento por hash, as assinaturas e os dados internos. Em pe.jsonl, cada linha iniciada por "v" define índice e valor [bytes, SHA-256, ocorrências]. A última linha contém a lista paths. As linhas numéricas são [artefato, índice do caminho, índice do valor], com índices a partir de zero. Em small, cada linha associa artefato aos arquivos internos.
- A transmissão inicial de objetos.zip sofreu corte no transporte. O blob incompleto foi descartado da árvore. O SHA-256 do ZIP local permaneceu idêntico e o Git confirmou o identificador integral após transferência em partes.

## Fechamento do mapa • complementos conferidos

A execução 52176663510 concluiu as quatro partes com sucesso. Os ZIPs de metadados 18001898967, 18002364333, 18002033073 e 18003025929 conferiram com os SHA-256 do GitHub antes e depois da leitura. Nos 254 pacotes há 65.896 entradas, das quais 52.376 foram classificadas como PE. Todos os 969 hashes PE distintos têm classificação nativa no índice recuperado. Nenhum PE adicional, excesso de tamanho ou limite de aninhamento sinalizado. Os 52.385 caminhos em comum com o índice de 18002636241 coincidem por SHA-256. Os 721 pacotes menores acrescentam 2.100 registros internos. Nenhum arquivo identificado por extensão WAV, MP3, OGG, OPUS, M4A ou FLAC nesses conjuntos. A trilha aprovada continua sem identificação inequívoca.

### Vídeo • dependência ausente na composição

O último pacote com o auxiliar por ID entre 72 ocorrências foi 17505201827, commit 3ebe04db, versão 3.0.25. O fluxo `.github/workflows/zeuvoryx-candidate-326.yml` criado em 3ac5b76e manteve a chamada ao caminho relativo `media-verifier/c2patool.exe`, sem etapa explícita para incluí-lo em dist. Primeiro pacote 3.0.26 observado sem o auxiliar em 17552159669, commit f8addbb1. A composição de 100012d8 no recibo 17987886447 também não lista o auxiliar. A perda ocorreu no empacotamento. A tela permaneceu.

A execução Windows 52176863191, job 161344842081, em lab-327-video-09-10-100012d, commit c4cba891, recuperou o auxiliar apenas em diretório temporário. c2patool 0.29.0, 29.233.152 bytes, SHA-256 `53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1` preservado, Authenticode NotSigned. TestLabVideoNegative passou em 0,01 s. A execução anterior 52176824060 falhou no YAML da sonda. Inclusão permanente e validação positiva de vídeo assinado permanecem sem prova.

### Posições de referência

Primeira posição em bytes a partir de zero, UTF-8, nos EXEs da tabela de identidade. As ocorrências identificam texto no binário, sem garantir execução.

| Marcador | 17589037832 | 17944158520 |
|---|---:|---:|
| AssignProcessToJobObject | 4435592 | 7655678 |
| CreateJobObjectW | 4412944 | 7626516 |
| CurrentWorkers | 6045188 | 9357342 |
| GlobalMemoryStatusEx | 4421846 | 7640946 |
| ProcessFailed | 3688193 | 6651675 |
| WinVerifyTrust | 4407091 | 7620804 |
| exportReport | 4401969 | 7614241 |

No EXE 17589037832, validateReportJSON315 aparece em 6218815 e AwaitResultContext em 6221705. No 17944158520, ZEUVORYX-3.0.27-LAB.exe aparece em UTF-16LE em 19772660.

A coleta 52174235615 tem filtros de tamanho e orçamento de leitura mais restritos. Não foi usada como prova de cobertura. Para retomar, preservar os anexos e não repetir jobs. Permanecem pendentes a assinatura do candidato sem bytes disponíveis, os demais casos sem correspondência, a identificação da trilha e a integração do auxiliar de vídeo. Nenhuma promoção autorizada.
