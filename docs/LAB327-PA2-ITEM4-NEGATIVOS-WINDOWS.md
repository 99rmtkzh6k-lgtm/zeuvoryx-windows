# LAB327 P-A.2 — item 4: provas negativas da limpeza (27/12/2026)

Ordem de Leonardo Alexandre Botelho: somente item 4, após aprovação dos itens 1–3 no escopo já provado. Cadeado ATIVO; P-A VERMELHO/FECHADO; P-B não iniciado; item 5 bloqueado.

## Prova
- Base e184d470c2fc121ecdb41dfa439e221c5f21ce99; commit de testes 5a6e72606ce7a2804cbf29f61e2295be83a35417. Comparação GitHub: 1 à frente, 0 atrás; somente dois arquivos novos: pa2_item4_windows_test.go e .github/workflows/lab327-pa24.yml. Nenhuma alteração de produção, MAIN, patrimônio, imagens, instalador ou testes anteriores.
- Run 52093464630, job 161077447377, SUCCESS em Microsoft Windows Server 2025; logs reais, somente dois testes novos, sem repetir itens aprovados.
- TestPA24SharingViolation PASS: arquivo .tmp elegível antes da abertura, handle exclusivo real criado; pa2Open confirmou ERROR_SHARING_VIOLATION=32; pa2ApplyTemp retornou deleted=0 bytes=0 skipped=1. Handle permaneceu válido, conteúdo original lido com handle ainda aberto e arquivo íntegro após fechar apenas o handle próprio do teste. Sem nova tentativa ou contorno.
- TestPA24OutsideSymlink PASS: link de arquivo .tmp preexistente dentro do diretório temporário de teste, alvo fora, excluído da prévia; segundo link introduzido depois da prévia recusado na aplicação (deleted=0 bytes=0 skipped=1). Ambos os links, vínculos aos alvos, conteúdo externo e candidato original preservados. Somente fixtures próprias em diretórios temporários isolados.

## Recusa e informação ao usuário
Inspeção de maintenance_pa2_windows.go, desktop_windows.go e desktop.html na base: arquivo recusado durante aplicação permanece; pa2ApplyTemp incrementa skip e não soma remoção nem bytes; cleanupResult guarda "skipped" da operação em memória e cleanupStatus entrega o total; UI exibe "ignorados" junto às remoções/bytes lógicos. Não há registro persistente por arquivo nem motivo individual no resultado; item excluído já na prévia (ex.: symlink existente) não entra no plano e não incrementa skipped da aplicação. Informação na UI por inspeção de código, não execução instalada. Não afirmar recibo persistente de limpeza ou aviso individual.

## Portão
Item 4: duas provas negativas PASS, aguardando aceite do proprietário. 02 e 03 AMARELO até prova cumulativa instalada. Item 5 NÃO iniciado, nenhum instalador novo, nenhuma release, nenhum desbloqueio. P-A permanece VERMELHO/FECHADO, cadeado ATIVO, P-B não iniciado. PARE nesta etapa.
