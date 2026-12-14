# Ícone do Zone Builder

- `zonebuilder.svg`: símbolo dourado (192×192) de um pino sobre o perímetro de uma zona isométrica. A barra de título usa o símbolo sem fundo.
- `zonebuilder.ico`: o mesmo símbolo com fundo transparente em PNGs de 16, 20, 24, 32, 40, 48, 64, 128 e 256 px.
- `cmd/zonebuilder/rsrc_windows_amd64.syso`: o `.ico` como recurso #1 do executável, que o Gio usa na janela e na barra de tarefas.
- `icon.go`: embute o SVG (pacote `appicon`); a interface desenha o ícone como marca no canto superior esquerdo, pelo renderizador de SVG de `internal/ui/icon`.

Para regenerar depois de mudar o SVG:

```sh
cd assets/icon
npm i --no-save @resvg/resvg-js
node build-ico.mjs zonebuilder.svg zonebuilder.ico
cd ../../cmd/zonebuilder
go generate
```
