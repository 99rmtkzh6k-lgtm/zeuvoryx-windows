# Etapa C P0 lote 2 — 28/35
ZIP predecessor SHA256 59fccf99886f1a017324d0268a835fbc0b99cffdf0aa04cbce8bf16c2e68e803; ZIP 17773989615 SHA256 ded3afff747ba080eefd1190cfc5f730fec98021b820e6232f937e32aeef0ac4. Ambos rechecados. zipfile leitura direta, gofmt stdin/stdout, diff normalizado.
|Arquivo|SHA256 bruto antes|SHA256 bruto depois|Decisão|
|---|---|---|---|
|scan_power_windows_test.go|6d35097ba2770bf6543af982089cd6b1adceb441dea3acc697f5f0183f88bad8|9b1aced2bd874fef1f07ffdf44d028ae2f6adba01303ce49d23530315ca8c13a|gofmt igual; testes energia/bateria/falha L10,21,29,37; aceitar|
|performance308_windows.go|e1e208f70c4318a9363092f26dac23111abe577ec5866ff0a60daf2ed643c922|e35c3aa1704da66ff793992da31329c686bfee3fccec7b557d7e2705f54768da|diff normalizado L160 log 3.0.10-lab→3.0.27-lab; aceitar|
|performance308_windows_test.go|bf9ef0dd7f64dea0d7fcc3e84baddb6ce56e431983fc99d7b9a61459e0c0d850|65634109569618aab682fd5a226cacb2a6d77f3bd6ace680edafa43faeb5f041|gofmt igual; matemática/nativo L10,28; aceitar|
|optimization310_windows.go|7756f7ccc735b8f2a63876cafcadbd3472c2866b9e51b9dc30c2b6a3d7ef4ddf|ea06770e9013a567ce9faa0c85402ce62adc370b0f3d789ce63e0c2637a5c417|gofmt igual; raiz/handle/preview/apply L38,69,99,137; aceitar|
|optimization310_windows_test.go|d5b6bd420731fe9ac62721c2cb46acbd995546bbfd021d3ff7bc2dd268812bef|63e05af33eec92155c924f01f273193c7d2750a09ede4b73001d783d053589e2|gofmt igual; limpeza seletiva L10; aceitar|
|driveopt310_windows.go|017471ebfd0a543e775d8af38d95ffe34c93f99f3d9defd6e5b438a6504fd0ed|26503c8d79b98f16ca497f62f221794c2edb458be24821e9acbf8339963986bb|gofmt igual; argumentos e otimização L11,35; aceitar|
|driveopt310_windows_test.go|23c77eabe04d68da50d4eae2240b1a367476adc03b25f20ea53eca03f3946405|f916de4113998a292943453abdfc3a30df776717d45423b7300d94d9070e9bf5|gofmt igual; argumentos L5; aceitar|
7 aceitos neste lote; acumulado documental 28/35, 24 aceitos, 1 preservar/validar, 3 ajustes. Testes não executados; validar limpeza, UAC, energia e métricas futuramente. Gate vermelho. MAIN antes 0bc833b65cc6d28b436465f77c89ff37bbd32a60. Sem alteração funcional, compilação ou execução.