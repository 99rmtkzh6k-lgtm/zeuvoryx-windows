# Rodada 6 — Interface e identidade — 24/12/2026

Base documental 75f67c0c94f2cdacf773fa631abbf3db3af6d361. Prova rodada 5: zero workflows consultados por head_sha. 73 IDs anteriores preservados; 16 novos; total 89. Nenhuma compilação ou teste novo. Árvore documental contém componentes históricos; não é prova de integração 3.0.27. Guia/ícones/manifesto/AppUserModelID atuais U até recuperar fontes e validar. H histórico; V verificado; P planejado; I implementado em fonte histórica observada; T testado; F falha; R regressão; A aprovado como requisito; X excluído; U não verificado. Nenhum PASS físico novo.

## Evidência estática relida
- CENTRAL_SEGURANCA_318.md: 218437ae8c5578f560f58de35b4ddcca066b615f
- familygate/policy.go: e8d40dcdc9bb99751fce9bdc6acbd03778779aa6
- single_instance309_windows.go: 8b630c60ce48651c812aaf311efe1ddfd7d11511
- locales/ui.tsv: c9c5187b03de1fbccd6d0c4802a5448fbb353a55
- qa/security-center/test_contracts.ps1: 4c5a498701c5acd4da589018f39994042dd78329

## Referências Microsoft a conferir na implementação
- https://learn.microsoft.com/en-us/windows/win32/shell/appids
- https://learn.microsoft.com/en-us/windows/win32/menurc/versioninfo-resource
- https://learn.microsoft.com/en-us/windows/win32/sbscs/application-manifests
- https://learn.microsoft.com/en-us/windows/apps/design/accessibility/accessibility-overview
Referências indicadas, não consultadas nesta rodada; metas próprias não são certificação Microsoft.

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
