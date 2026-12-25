# Etapa 00 — cobertura de testes PR2 versus PR3

Revisão literal dos patches autenticados no commit 68ba7c44910fb5112e00220815c2af2d3b5cd45d, sem execução.

| Teste PR2 | Cobertura em compat_pr3_test.go | Decisão |
|---|---|---|
| engine/scan_upgrade_integration_test.go | Parcial: PR3 testa 8 arquivos/16 bytes e callback bloqueado, mas não monotonicidade nem relação n/bytes em 100 arquivos | Preservar regressão de progresso de 100 arquivos, adaptar assinatura vigente; não exigir callback final síncrono sem contrato |
| olympus_test.go | Parcial: PR3 testa dois IOC em ZIP danificado e cobertura parcial, mas não scanRoots com 3 arquivos, 3 achados, bytes e cancelamento | Preservar regressão de scanRoots e achados em teste de scanner com nome atual, sem restaurar jogo ou marca obsoleta |

PR3 acrescenta TestPR3DamagedEntryPreservesOtherFindings e TestPR3BlockedProgressDoesNotHoldWorkers. Preservar ambos. Compatibilidade de assinatura callback e cobertura dos demais testes U. Nenhum teste executado.

Lacunas anteriores: {"P0":107,"P1":26}; total 133. Contagem de risco documental, não resolução semântica. Nenhuma restauração automática. Comparação integral Git/gerado e decisões finais ainda abertas.
