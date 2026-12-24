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
