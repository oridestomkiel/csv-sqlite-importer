# csv-sqlite-importer

CLI em Go para importar arquivos CSV para SQLite e executar queries básicas com facilidade.

## 🎯 Objetivo

Ferramenta de linha de comando eficiente para importar dados CSV em bancos SQLite e realizar consultas SQL, ideal para análise rápida de dados e prototyping.

## ⚡ Instalação

### Pré-requisitos

- Go 1.21 ou superior
- GCC (para compilação do driver SQLite)

### Instalar Dependências

```bash
make install
# ou
go mod download
```

### Build

```bash
make build
# ou
go build -o csv-importer ./cmd/csv-importer
```

## 🚀 Uso Rápido

### Importar CSV para SQLite

```bash
./csv-importer import dados.csv --table usuarios --database app.db
```

Saída:
```
✅ Importação concluída: 150 linhas inseridas na tabela 'usuarios'
📊 Banco: app.db
```

### Executar Query

```bash
./csv-importer query "SELECT * FROM usuarios LIMIT 10" --database app.db
```

Saída:
```
id | nome | idade | cidade
----------------------------------
1 | João Silva | 30 | São Paulo
2 | Maria Santos | 25 | Rio de Janeiro
3 | Pedro Costa | 35 | Belo Horizonte
...

📊 Total: 10 linhas
```

### Listar Tabelas

```bash
./csv-importer list --database app.db
```

Saída:
```
📋 Tabelas disponíveis:
----------------------------------------
  • usuarios
  • vendas
  • produtos
```

## 📖 Exemplos Detalhados

### Criar CSV de Exemplo

```bash
cat > vendas.csv << EOF
data,produto,quantidade,valor
2025-01-01,Notebook,5,3500.00
2025-01-02,Mouse,20,45.00
2025-01-02,Teclado,15,120.00
EOF
```

### Importar com Delimitador Personalizado

```bash
# CSV com ponto-e-vírgula
./csv-importer import dados.csv --table vendas --delimiter ";" --database vendas.db
```

### Queries Complexas

```bash
# Agregação
./csv-importer query "SELECT produto, SUM(quantidade) as total FROM vendas GROUP BY produto" --database vendas.db

# Filtros
./csv-importer query "SELECT * FROM vendas WHERE valor > 100" --database vendas.db

# Ordenação
./csv-importer query "SELECT * FROM vendas ORDER BY data DESC LIMIT 5" --database vendas.db
```

### Especificar Banco de Dados

```bash
# Flag pode ser usada globalmente
./csv-importer --database /path/to/custom.db list
./csv-importer --database /path/to/custom.db query "SELECT COUNT(*) FROM users"
```

## 🛠️ Desenvolvimento

### Executar Testes

```bash
make test
# ou
go test -v ./tests/...
```

### Lint e Formatação

```bash
make lint    # Verificar código
make format  # Formatar código
```

### Exemplo Completo

```bash
make run
```

Este comando:
1. Cria um CSV de exemplo
2. Importa para SQLite
3. Executa query
4. Limpa arquivos temporários

## 🐳 Docker

### Construir Imagem

```bash
make docker-build
# ou
docker build -t csv-sqlite-importer .
```

### Executar no Docker

```bash
# Preparar dados
mkdir -p data
cat > data/users.csv << EOF
name,email,age
João,joao@example.com,30
Maria,maria@example.com,25
EOF

# Importar
docker run -v $(pwd)/data:/data csv-sqlite-importer import /data/users.csv --table users --database /data/app.db

# Query
docker run -v $(pwd)/data:/data csv-sqlite-importer query "SELECT * FROM users" --database /data/app.db

# Listar tabelas
docker run -v $(pwd)/data:/data csv-sqlite-importer list --database /data/app.db
```

## 📋 Comandos Disponíveis

### import

Importa arquivo CSV para tabela SQLite.

```bash
csv-importer import <arquivo.csv> --table <nome> [flags]
```

**Flags:**
- `-t, --table` (obrigatório): Nome da tabela
- `-d, --delimiter`: Delimitador do CSV (padrão: `,`)
- `-b, --database`: Caminho do banco SQLite (padrão: `data.db`)

### query

Executa query SELECT no banco SQLite.

```bash
csv-importer query "<SQL>" [flags]
```

**Flags:**
- `-b, --database`: Caminho do banco SQLite (padrão: `data.db`)

**Nota:** Apenas queries `SELECT` são permitidas por segurança.

### list

Lista todas as tabelas no banco SQLite.

```bash
csv-importer list [flags]
```

**Flags:**
- `-b, --database`: Caminho do banco SQLite (padrão: `data.db`)

## 🧪 Testes

O projeto inclui testes cobrindo:
- ✅ Criação de banco e tabelas
- ✅ Inserção de dados
- ✅ Execução de queries
- ✅ Leitura de múltiplas linhas

```bash
go test -v ./tests/...
```

## 📊 Makefile Targets

| Comando | Descrição |
|---------|-----------|
| `make install` | Instalar dependências Go |
| `make dev` | Executar em modo desenvolvimento |
| `make build` | Compilar binário |
| `make test` | Executar testes |
| `make lint` | Verificar código (vet + fmt) |
| `make format` | Formatar código |
| `make run` | Executar exemplo completo |
| `make docker-build` | Construir imagem Docker |
| `make docker-run` | Executar exemplo no Docker |
| `make clean` | Limpar arquivos gerados |

## ⚠️ Limitações

- Apenas queries `SELECT` são permitidas via comando `query`
- Todos os campos CSV são importados como `TEXT`
- Nomes de colunas são sanitizados (espaços → underscores, lowercase)
- Não há suporte para tipos de dados complexos
- Sem suporte para relações entre tabelas

## 🗺️ Roadmap

- [ ] Inferência automática de tipos de dados
- [ ] Suporte para UPDATE e DELETE (modo admin)
- [ ] Import incremental (apenas novas linhas)
- [ ] Export de tabelas para CSV
- [ ] Suporte para JSON como formato de entrada
- [ ] Interface web simples

## 📄 Licença

MIT License - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -m 'feat: adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 🔗 Links Úteis

- [go-sqlite3](https://github.com/mattn/go-sqlite3) - Driver SQLite para Go
- [cobra](https://github.com/spf13/cobra) - Framework CLI usado
- [SQLite](https://www.sqlite.org/) - Banco de dados embarcado

---

**Feito com ❤️ usando Go 1.21**
