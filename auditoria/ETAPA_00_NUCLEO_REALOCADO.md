# Etapa 00 — revisão estática dos três arquivos realocados

Universo correto: 74 diferenças em caminhos comuns + 3 realocações divergentes = 77. Fonte ZIP autenticada 17773989615; original bf633fe1.

| Arquivo | Evidência literal | Decisão | Testes a preservar |
|---|---|---|---|
| engine/scanner.go | examineUnchecked(ctx...), readArchiveEntry(ctx...), NewScanProgress, Finish, Publish, Cancelled, ErrorCount e Summarize presentes; API Scan mantém parâmetros | Manter gerado como base; equivalência Build48 não comprovada | TestCancellationBeforeFileScan, TestArchiveEntryLimits, TestConcurrentScans, TestUpgradeProgressMonotonic, TestPR3DamagedEntryPreservesOtherFindings, TestPR3BlockedProgressDoesNotHoldWorkers, TestOlympusParallelAndFullHash; gates QuickControlled/CancelActual/QuarantineRoundTrip |
| engine/quarantine.go | addWithHash, protectedRoots, checkProtected, quarantineHash, stableFile antes de remover; copyClosed mantém SHA256, tamanho, O_EXCL, Sync; Restore mantém não sobrescrever e acrescenta verificação prévia do hash | Manter gerado; confirmação humana nos chamadores, Unicode/caminhos longos e TOCTOU ainda U | TestQuarantineRestore, TestQuarantineRejectsTamperedCopy, TestUpgradeIntegratedIOCAndRestore; testes negativos de confirmação, caminhos protegidos, Unicode e troca concorrente |
| engine/pe.go | analyzePE estático, boundedImportedSymbols presente; indexImportSymbols substitui substring; pesos 45→30, 10→5, extensão 35 inalterado | Reconciliar seletivamente após validar corpus e justificativa; não aceitar redução de detecção sem prova | TestPEFileWithoutHeader, Test307BoundedImports; acrescentar regressão de símbolos exatos, PE truncado, corpus benigno e indicadores combinados |

Presença de testes confirmada no ZIP para os nomes Test* existentes acima; gates Build48 históricos, não executados neste turno. Nenhuma prova de desempenho ou equivalência funcional. 74 caminhos comuns, 54 decisões, 133 vínculos e cadeia ativa de exclusões continuam abertos. Sem alteração funcional.
