# Script de backup projeto A Ciência da Lua

Este projeto é um script em GO que faz o backup do banco de dados postgresql do projeto A Ciência da Lua.

## Como usar

1. Crie um arquivo .env na raiz do projeto e adicione as seguintes variáveis:

```env
DB_CONTAINER=acienciadalua_db_prod
DB_NAME=acienciadalua
DB_USER=luiz
DB_PASSWORD=password123
```

rode no terminal:

```bash
chmod +x main.go
./main.go
```

o backup será criado na raiz do projeto no formato backupYYYY-MM-DD_HH-MM-SS.sql


## O que cada variável faz:


