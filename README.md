# S21 Linux Doctor Go

Auditor modular para Ubuntu/Debian, pensado para estações de desenvolvimento, VPS, Docker hosts e servidores da Solução21.

## Build

```bash
go build -o s21ld ./cmd/s21ld
```

## Uso

```bash
./s21ld --profile desktop-dev
./s21ld --profile vps --json
```

## Perfis

- `desktop-dev`: estação de desenvolvimento; i386, UFW e SSH são contextuais.
- `vps`: servidor remoto; UFW/SSH passam a ter peso maior.
- `docker-host`: foco em Docker.
- `server`: Linux servidor genérico.

## Módulos atuais

- System Doctor
- APT Doctor
- Docker Doctor
- PHP Doctor
- Node Doctor
- Git Doctor
- Security Doctor
- Performance Doctor
- Tools Doctor

## Saídas

Gera relatórios em Markdown, HTML e JSON em `~/s21-linux-doctor-reports`.

## Roadmap

- Arquivo YAML real de configuração.
- Correções automáticas transacionais com rollback.
- Exportador Prometheus.
- Integração com dashboard Web.
- Binários `.deb`, `.rpm` e AppImage.
