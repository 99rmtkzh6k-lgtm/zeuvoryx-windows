# LAB 327 | custódia e reconstrução C2PA 0.29.0

Rodada 8 | execução 52208595599, job 161446846508, commit 2e2d8c2f2afef1a12284818a4082f4220e4e0fba. Somente laboratório. Nenhuma promoção.
Origem 99rmtkzh6k-lgtm/zeuvoryx-windows, lab-classics-04, 3ebe04db86cf68c39adda30714cd331296096616, run 50955855438, artefato 17505201827.
SHA-256 do ZIP de origem segundo GitHub (metadado, sem baixar o conjunto): ae33013245aff17a1f667afa6b887e5428e47dbc4c2b1a81a1da5e2170f2ee36.
Leitura HTTP 206 do diretório e membro único media-verifier/c2patool.exe, 29233152 bytes, CRC do ZIP e SHA-256 antes e após gravação: 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1.
Referência histórica Authenticode NotSigned, run 52176863191. O hash identifica bytes, não atesta confiança.
Cópia isolada c2patool.exe.bin, artefato 18013944570, ZIP sha256:e051bfeee57d69670b33dcbde6e8aded3e3853f376a85a6450a44933c34ee54b, expira 2027-03-28T02:19:18Z. Custódia temporária. Não reinstalar no candidato.
Consulta direta de metadados falhou HTTP 400 no conector na rodada 7. Confirmado via listagem de artefatos da execução de origem.

## Rodada 9 | receita, sem execução de build

Fonte https://github.com/contentauth/c2patool/tree/487e5428429f7637af95b93829bd483e9a8e3e59 (v0.29.0).
Ver .github/workflows/c2patool-release.yml e Makefile, alvo build-release-win.
Windows x64 isolado, Visual Studio Build Tools C++ e SDK Windows, Rust stable x86_64-pc-windows-msvc com llvm-tools-preview, GNU Make para make release. Registrar imagem, versões MSVC/SDK, flags e caminho. O job de origem usa stable móvel. Não assumir reprodutibilidade bit a bit.

```powershell
$ErrorActionPreference = 'Stop'
git clone --branch v0.29.0 --depth 1 https://github.com/contentauth/c2patool.git c2pa0290
if ($LASTEXITCODE) { throw 'clone' }
Set-Location c2pa0290
if ((git rev-parse HEAD) -ne '487e5428429f7637af95b93829bd483e9a8e3e59') { throw 'fonte' }
if ((git hash-object Cargo.lock) -ne 'bb7dc9dd238c5abbb5919ed62ad209386888577e') { throw 'lock' }
rustc -Vv
cargo -V
if ((rustc -Vv) -notcontains 'host: x86_64-pc-windows-msvc') { throw 'host' }
cargo build --release --locked
if ($LASTEXITCODE) { throw 'build' }
$rebuilt = (Get-FileHash -Algorithm SHA256 target/release/c2patool.exe).Hash.ToLowerInvariant()
$original = '53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1'
$reason = if ($original -eq $rebuilt) { 'iguais' } else { 'divergem: investigar versões Rust/MSVC/SDK, flags, caminhos e metadados PE. Hipóteses sem causa confirmada.' }
[pscustomobject]@{resgatado=$original; reconstruido=$rebuilt; resultado=$reason} | ConvertTo-Json | Tee-Object -FilePath ../comparacao-lab.json
```

O Makefile usa cargo build --release. --locked acrescentado para impedir resolução divergente. Comparar EXE com EXE. Divergência pede diagnóstico e testes de equivalência, sem reprovação nem aprovação automática. Preservar as duas cópias separadas. Nenhum hash reconstruído disponível nesta rodada.
