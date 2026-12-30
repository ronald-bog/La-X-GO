$env:CGO_ENABLED="1"
$env:PATH = $env:PATH + ";C:\Users\Natsoftx\AppData\Local\Microsoft\WinGet\Packages\MartinStorsjo.LLVM-MinGW.MSVCRT_Microsoft.Winget.Source_8wekyb3d8bbwe\llvm-mingw-20261215-msvcrt-x86_64\bin"
go build -o LaX.exe -ldflags "-H=windowsgui -s -w" .