# Galeria do Olimpo — ZEUVORYX LAB
Coleção inaugural: doze deuses olímpicos. A lista segue Zeus, Hera, Poseidon, Atena, Apolo, Ártemis, Afrodite, Ares, Hermes, Hefesto, Deméter e Dionísio. Héstia aparece no lugar de Dionísio em algumas tradições; Hades e outros personagens não integram esta série. Arquimedes é histórico e fica fora da coleção.
As artes são interpretações originais geradas para o projeto, não reproduções de obras existentes. A série não pretende abarcar todo o corpus mitológico. Formato horizontal, arquivos JPEG compactados mantendo dimensões nativas. Catálogo em PT/EN/ES; visualização ampliada com botão explícito de download, sem alterar automaticamente o papel de parede ou configuração do Windows. Sem dependência de serviço de imagem, rede, scanner, voz ou polling durante o uso da galeria. Cada obra no catálogo aponta para um JPEG local com ID único.
Fontes literárias de referência da tradição mitológica: Hesíodo, Teogonia; Hinos Homéricos; Pseudo-Apolodoro, Biblioteca. Existem variantes entre fontes.
## Inclusão de novas obras
1. Acrescente o JPEG original em `art/`, usando ID único no padrão `014-medusa.jpg` (somente ASCII, números, hífens).
2. Acrescente uma linha a `catalog.js` com o mesmo ID, três títulos, três categorias e três descrições (PT/EN/ES). Não altere o motor de galeria.
3. Execute `node smoke.cjs`. O teste exige correspondência exata entre arquivos e catálogo, ID único, JPEG válido, tamanho de até 2 MiB, e permite crescer até 100 obras. O contador atualiza automaticamente.
4. Faça commit de ambos os arquivos. A compilação do host copia toda a pasta recursivamente. Nenhuma alteração no scanner ou nova geração de imagem necessária.

Teste de integridade: `node smoke.cjs`. A integração com o host WebView2 e o diálogo de gravação no Windows precisam de validação real antes da distribuição comercial.
