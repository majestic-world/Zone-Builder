<p align="center">
  <img src="./assets/icon/zonebuilder.svg" width="96" height="96" alt="">
</p>

<h1 align="center">Zone Builder</h1>

<p align="center">
  <strong>Editor desktop de zonas e spawns para servidores de Lineage II.</strong><br>
  Abra os mapas do cliente em 3D, desenhe zonas sobre o terreno e gere o XML para o servidor.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Plataforma-Windows%20x64-356FA3" alt="Plataforma: Windows x64">
  <img src="https://img.shields.io/badge/Linguagem-Go-356FA3" alt="Linguagem: Go">
  <img src="https://img.shields.io/badge/Interface-PT--BR%20%2F%20EN-356FA3" alt="Interface: português e inglês">
</p>

<p align="center">
  <a href="#compilação"><strong>Compilar e executar</strong></a> ·
  <a href="#documentação">Documentação</a>
</p>

<br>

<p align="center">
  <img src="./assets/image.png" width="90%" alt="Editor 3D com uma zona de paz selecionada sobre a praça de Giran e o painel de altura aberto.">
</p>

## Documentação

- [Guia de uso](./docs/uso.md): abra um mapa, crie zonas e exporte o XML.
- [Áreas de spawn](./docs/uso.md#popular-zona): distribua monstros e confira as posições no mapa.
- [Desenvolvimento](./docs/desenvolvimento.md): opções de execução, traduções e verificação manual.
- [Glossário](./GLOSSARY.md) e [decisões de arquitetura](./docs/adr/).

## Compilação

Requisitos: Windows de 64 bits, Go 1.27.1 ou mais recente, PowerShell 7 (`pwsh`) e `make`.

```sh
make build
```

Abra `bin/Zone Builder.exe` e selecione a pasta do cliente de Lineage II que contém `Maps`. Mantenha `libEGL.dll` e `libGLESv2.dll` ao lado do executável.

## Licenças e créditos

Zone Builder — By Mk. Distribuído sob a [licença MIT](./LICENSE).

Componentes de terceiros: [ANGLE](./third_party/angle/LICENSE) (BSD), [ícones Lucide](./internal/ui/icon/lucide/LICENSE) (ISC) e [fonte Inter](./internal/ui/fonts/LICENSE-Inter.txt) (SIL Open Font License).
