# ZEUVORYX Security Scanner — preflight isolado

Status: **candidato experimental, não comercializável nem instalável**.

## 21/12/2026 — ZVX-COM-001: linha comercial Security Scanner, primeiro preflight (não homologado)

Ordem do titular: simplificar o produto para varredura complementar realmente funcional e comercializável, sem vender promessa. [Plano e critérios de aceite #9](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/issues/9). Branch `commercial-security-scanner` derivada do commit `f2d3662e1ba2bbad07e9c08927bbdaea8ee19576` da [Build 53 #14](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/46211231692). Build 53 falhou na etapa 42 de aceitação de jogos; compilação/smoke e regressões do motor passaram, mas instalador, migração e ciclos instalados foram pulados. Referência histórica de CI instalado: build 37, execução 45907933046, sem homologação física.

Primeiro incremento técnico: preflight exclusivo sem jogos/controle parental: não invocar gerador Arcade, não gerar bindings familiares, não incorporar catálogo/ativos, não copiar licença de jogo não distribuído. Separar as correções comuns do scanner de `lab/prepare_build48.py` (cancelamento honesto, progresso e volume, traduções, velocidade, manutenção) da transformação exclusiva dos jogos. Preservar o gate nativo Build48 de rápida, cancelamento e quarentena e o restante dos testes de segurança. Adicionar guardas de marcadores HTML/bindings e dependências Go, com falha se houver escopo excluído; manter o gate dos jogos na linha LAB. Não dispensar teste funcional do scanner. Preflight é experimento de geração sobre identidade-base 3.0.23 LAB, **não** nova versão distribuível; impedir qualquer instalador/entrega e incrementar/sincronizar identidade quando houver candidato funcional de edição comercial. Não alterar Windows Defender, SmartScreen, main funcional ou Macintosh; não contratar.

Validação local em Linux: sintaxe Python e YAML dos arquivos preparados; quatro testes unitários de escopo com fixture sintética passaram (detecção de marcador proibido em UI/Go, ausência de marcador obrigatório, arquivo nativo gerado e correções comuns). Não houve geração/compilação real Windows nesta etapa: aguardar CI do commit, sem pacote comercial. Ainda faltam escopo definitivo (IA, C2PA, otimizador, atualizador experimental, proteção residente e demais módulos não homologados), testes físicos 4/8/16 GiB, cancelamento watchdog, estabilidade, efetividade incremental real, falsos positivos, licenças exatas/SBOM, privacidade, instalação, assinatura e Microsoft Store. Perfil de 2 GiB somente se comprovado. ClamAV GPLv2 separado/processo e fonte correspondente, FreshClam oficial gratuito; respeitar direitos de todos os componentes. ClamAV recomenda 3 GiB RAM em sistema sem demais cargas e 5 GiB livres: https://docs.clamav.net/. EICAR é somente artefato de teste: https://www.eicar.org/download-anti-malware-testfile/. MSIX/EXE: https://learn.microsoft.com/windows/apps/package-and-deploy/publish-first-app. Sem release/alteração de preço ou About enquanto preflight; não apresentar como produto aprovado. Acompanhamento: consultar a execução associada ao SHA e registrar status/resultado; não alegar continuidade autônoma.



## Identidade comercial proposta

Scanner antimalware sob demanda de segunda opinião e diagnóstico de segurança. Não substitui a proteção residente.

## Critérios seguintes

A lista normativa de trabalho está na [issue #9](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/issues/9). Validar a compilação do preflight e sua exclusão real de jogos/parental antes de decidir a próxima implementação. Não promover o pacote LAB da Build 53 para a Store.
