# Script de backup projeto A Ciência da Lua

Este projeto é um script em GO que faz o backup do banco de dados postgresql do projeto A Ciência da Lua.

## Tecnologias utilizadas
- GO

## Como usar
1. Crie um arquivo .env na raiz do projeto e adicione as seguintes variáveis:

```env
DB_CONTAINER=
DB_NAME=
DB_USER=
DB_PASSWORD=
BACKUP_PATH=
```

rode no terminal:

```bash
chmod +x main.go
./main.go
```

o backup será criado no caminho especificado no formato backupYYYY-MM-DD_HH-MM-SS.sql

## 🔐 Segurança
Nunca compartilhe seu arquivo .env em repositorios publicos.


