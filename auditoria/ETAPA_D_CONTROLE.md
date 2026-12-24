# Etapa D — controle parcial

Base b36150cbf299674311742f5398e17c239ab44dcf; MAIN 0bc833b65cc6d28b436465f77c89ff37bbd32a60. Branch lab-etapa-d-327. Original e MAIN comparados sem diferenças após os dois commits iniciais. main.go blob 979d52c19b4dc5ddf379e9ad15273879340b639a.

- 7feca7f435e67f0b0d12da29a0dd4acbf39ac0f1: setup309.iss, autostart unchecked, uma linha. Teste previsto: instalação nova sem seleção não cria atalho; seleção explícita cria um único atalho; upgrade com preferência anterior exige validação.
- 0968599a5b3db4acb9846b995cfd599efd1a8769: go.mod 1.23 para 1.24.13, alinhado à branch lab-327-safe-corrections e audit-sweep. go.sum ausente em ambas; não fabricar. Validar imports em cópia isolada com Go oficial, go list -mod=readonly -deps ./... e go mod tidy -diff; gerar go.sum somente se necessário pela ferramenta oficial. Nenhum teste executado.
- Actions: zero runs de evento push retornados para ambos os commits acima. Diff cumulativo contém somente go.mod e setup309.iss antes deste documento.
- updater/secure_test.go: blob aa39951ded11372d441586ffea049ca01d86297e coincide com lab-updater-build49, lab-assistant-3.0.26 e lab-327-safe-corrections. MAIN possui variante 9f6138d2bdbcd3310f0fb32bfa25afb5e8dc5a94 de TestCompletedVersion com versões fixas; não restaurar cegamente pois Current=3.0.10. Caso fronteira específico ainda não autenticado contra predecessor requerido. Pendente.
- Lab303: preservar AppId, diretório, mutex e dados até mapear upgrade e configuração. Teste previsto: instalação anterior com dados, upgrade consentido, comparação de dados e atalhos, cancelamento sem perda. Não implementado.
- Consentimento: execução pós-instalação opcional e desmarcada; parâmetro ZEUVORYXUPDATE=1 não constitui assinatura nem consentimento administrativo. Operações elevadas exigem autorização explícita e UAC normal; não alterar main.go. Testes previstos: negar consentimento, cancelar UAC, instalação silenciosa sem execução não autorizada. Não implementado.
- Empacotamento: excluir __pycache__, *.pyc, *.pyo somente na distribuição; preservar fontes. Teste previsto: inspecionar manifesto do pacote e comparar árvore fonte. Não implementado.
- Matriz 54/133 e grafo 78/23 permanecem pendências paralelas sem contagem inventada.

Sem compilação integral, publicação, homologação ou execução de testes. Etapa D parcial.

## Baseline Windows 24/12
Run 51658356112 job 159681181299 failure; Go 1.24.13 windows/amd64 confirmed. EXIT dependencies=1 build=1 tests=1. 20 packages pass, 2 fail (root and engine), 4 skip. main.go:23 missing internal ui; engine/live_report309.go:4–6 undefined Report. Root scanner.go defines Report; root ui.go package ui; target engine/scanner.go and ui/ui.go absent. Historical windows-build.yml Organize project moves these sources and assets. No evidence of missing go.sum as primary cause. Commit edec69fac67bd3a358fe7fec8fee31673df5eeb7 reproduces layout only in runner, collision guard, no source change. Further generators and product artifact pending. Gate blocked.

## Trava anti-ciclo obrigatória
Uma correção por hipótese comprovada. Não repetir tentativa sem evidência nova. Erro repetido ou origem de símbolo/arquivo desconhecida: parar, registrar evidência exata e solicitar parecer independente Meta e Gemini antes de nova run. Proibido chute, inventar tipo/função/arquivo, mascarar erros ou reauditar aceitos sem regressão. Progresso: erro novo de camada seguinte ou verde. Run 3 somente após grafo de origem dos sete símbolos, hashes, ordem, diff de preparo revisado, exclusão de 2048/jogos próprios e preservação Classics externos. MAIN e original intactos.

## Run 2 e grafo estático parcial
Run 51658826633 job 159682752289 failure: dependencies=0 build=1 tests=1; organização PASS. Origem Git blob scanner.go a6541b87ad948f8a44d4702bd93253f9b21b87f3; ui.go ead67826444145004e52229a3f51e7bf05c2e66b. Hash destino runner não coletado.
| Ordem histórica (linha YAML) | Gerador / Git blob | Evidência de origem | Entrada → saída | Classe |
|---|---|---|---|---|
|2369|zeuvoryx_upgrade.py f891365fba398b11b59f1ddf0dc9ad2867757e27|43 readScanContent; 616 Partial|scanner organizado → scanner transformado (cadeia a validar)|necessário|
|2385|prepare_audit305.py f3f5d4480ccfc4868f52c4db7dd7ffee2cbef26b|15 ScanID/ScanMode; 44 atribuição|engine/scanner.go e main.go → temporários|necessário|
|2407|prepare_performance308.py 87ca40aa2a647e143055d2488d93b6a8695c436d|7–93 desktop/UI, não define sete símbolos|desktop_windows.go/desktop.html → mesmos|dispensável para origem dos sete; dependência transitiva não resolvida|
|2411|prepare_live_report309.py 05470eac2c8bdf1036c46582ba33e9d2e1348005|25 consumidor; 29–36 publicação|scanner/main/desktop → temporários|necessário para contrato de relatório, não origem dos sete|
|2421|prepare_integrated312.py 056e241f7f38fdedab7128b2b88c2cfe613adb11|16 SignatureState; 18 SignatureReports; 21 depende Partial|scanner e template lab/signature312_windows.go.txt → temporários|necessário|
|2427|prepare_parallel314.py 0f7594dd6caa5f5490768a7a664843aab2154ffe|27 Inventory314|scanner e lab/parallel314_windows.go.txt → temporários|necessário|
|2433,2435,2439|lab/test_arcade2048.py; prepare_games314.py|jogos próprios removidos|não executar|proibido|
Classics externos preservados. Origem textual dos sete localizada; cadeia completa de pré-requisitos, hashes de templates/saídas e diff de preparo ainda não fechados. Não disparar run 3. Não alterar main.go versionado.

## Pré-requisitos do preparo seco — bloqueio antes de execução
windows-build.yml blob 4a396f8a4bbe93a7f8654dc8e562162b37ec2357: patch_scan.py gerado/executado linhas 185–186; desktop_windows.go gerado 557, desktop.html 625 e 636; patch_guard.py 1623–1624; diagnostics 2322–2364. Upgrade linhas 714–725 exige engine/scanner.go, engine/pe.go, engine/quarantine.go, main.go, desktop_windows.go, desktop.html; cinco saídas novas com proteção de colisão. desktop_windows.go, desktop.html, engine/scan_upgrade.go, signature312_windows.go, parallel314_windows.go ausentes na árvore (404). Audit305 linhas 74–78 exige scanner, scan_upgrade, main, desktop Go/HTML. Integrated312 linhas 52–58 altera scanner, scan_upgrade, main, desktop e gera signature312_windows.go a partir de lab/signature312_windows.go.txt blob a5949414bd6d303b6f22e86d409049b9a87069cd; também substitui versão em árvore Go e setup, exige revisão. Parallel314 linhas 8,56 gera parallel314_windows.go a partir de lab/parallel314_windows.go.txt blob ec88ba18212a7944996783f1d08fcbce7a27e0ec e modifica main/scanner/desktop. Não executar cadeia reduzida sem reconciliar transformações intermediárias e colisões. Preparo seco Windows não executado; hashes de saída não disponíveis. Run3 bloqueada. Excluir games314 e arcade2048. main.go versionado intacto.

## Checkpoint executável de preparo seco
Commit e4c282ee9d373ef702fb72a580bf330c3291a252 adiciona somente .github/workflows/etapa-d-dry.yml (181 linhas). Run 51660825998 confirmada em processamento. Git archive em Windows temporário, organização com colisão bloqueada, patch_scan histórico extraído do YAML linhas 68–183, snapshots SHA256 e diff mesmo em falha do patch, upload de evidência. Não executa geradores posteriores nem compilação; não constitui Run3. MAIN e original comparadas identical, main.go versionado sem alteração. Próximo gate depende dos logs e revisão do diff; erro repetido/origem desconhecida exige parecer Meta/Gemini.

## Checkpoint 51660825998 concluído
Job 159689352369 failure, log final checkpoint atingido sem exceção Python; git diff --no-index retorna 1 por diferenças, propagado pelo shell. Artefato 17797748949 (61081 bytes) baixado e inspecionado: patch.diff e três snapshots presentes. SHA256 scanner A0FF841FD68DAC2DDAB8AE1C62BA1626A401F9097BCBD6E22B7F18199F53EA7F → 7D7056916E82359D11B045710B315F413D69752628BD80E821CFBE3E9C8AD375; main 09583BA70D3587DC9BC29726882E6E4597A0B715F819C2D4CB729F0B6B99113F → 35C56FE0469533C4437B8A03CD90195A3C790026441243CE60E6B485F090B974 (temporário). Correção única workflow 856b566bed97b3004dc9e39d65de41e835a6f105 aceita diff 0/1 e exit 0 após sucesso; falha real continua bloqueante. Desktop ainda não autorizado; Run3 bloqueada.
