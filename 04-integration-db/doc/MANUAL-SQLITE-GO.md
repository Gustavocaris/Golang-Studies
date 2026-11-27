# Manual: SQLite com Go

Guia de estudo para trabalhar com banco de dados SQLite em Go usando o pacote `database/sql`.

---

## Sumário

1. [Conceitos básicos](#1-conceitos-básicos)
2. [Preparando o projeto](#2-preparando-o-projeto)
3. [Conectando ao banco](#3-conectando-ao-banco)
4. [Os três métodos principais](#4-os-três-métodos-principais)
5. [Criar tabelas](#5-criar-tabelas)
6. [Inserir dados](#6-inserir-dados)
7. [Ler dados](#7-ler-dados)
8. [Atualizar e apagar](#8-atualizar-e-apagar)
9. [Juntar tabelas (JOIN)](#9-juntar-tabelas-join)
10. [Executar e visualizar](#10-executar-e-visualizar)
11. [Erros comuns](#11-erros-comuns)
12. [Exercícios sugeridos](#12-exercícios-sugeridos)

---

## 1. Conceitos básicos

Dois "idiomas" trabalham juntos:

- **SQL**: a linguagem que o banco entende (`CREATE`, `INSERT`, `SELECT`...).
- **Go**: leva o texto SQL até o banco e traz a resposta.

Três peças diferentes:

| Peça | O que é |
|---|---|
| `database/sql` | Pacote da biblioteca padrão do Go. É só a **interface** genérica, não fala com nenhum banco sozinho. |
| Driver (`github.com/mattn/go-sqlite3`) | O pacote que de fato conversa com o SQLite. Precisa ser baixado com `go get`. |
| `sqlite3` (programa de terminal) | Ferramenta para **olhar** o banco por fora. Não é usada pelo código Go. |

O SQLite é **um arquivo** (ex.: `test.db`). Não existe servidor para instalar; o driver cria o arquivo na primeira vez que o banco é aberto.

---

## 2. Preparando o projeto

```bash
go mod init go-sqlite                 # só na primeira vez
go get github.com/mattn/go-sqlite3    # baixa o driver
go mod tidy                           # organiza o go.mod
```

### Opções de driver

| Driver | Import | Nome no `sql.Open` | Observação |
|---|---|---|---|
| mattn | `_ "github.com/mattn/go-sqlite3"` | `"sqlite3"` | Usa CGO (precisa de `gcc`). |
| modernc | `_ "modernc.org/sqlite"` | `"sqlite"` | Go puro, sem compilador C. |

O **nome no `sql.Open` precisa bater com o driver importado**.

### Por que o import com `_`?

```go
import _ "github.com/mattn/go-sqlite3"
```

O `_` (import em branco) importa o pacote só para executar a função `init()` dele, que **registra o driver** com o nome `"sqlite3"`. Você não chama nada do pacote diretamente.

---

## 3. Conectando ao banco

```go
db, err := sql.Open("sqlite3", "./test.db")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

if err := db.Ping(); err != nil {
    log.Fatalf("não conectou: %v", err)
}
```

- `sql.Open` **não conecta de verdade**: só prepara o pool de conexões.
- `db.Ping()` força a primeira conexão e confirma que está tudo certo.
- `defer db.Close()` fecha o banco quando a função termina.
- O caminho `./test.db` é relativo à pasta onde você roda `go run`.

Para ativar chaves estrangeiras no SQLite (desligadas por padrão):

```go
db, err := sql.Open("sqlite3", "./test.db?_foreign_keys=on")
```

---

## 4. Os três métodos principais

| Método | Quando usar | Retorna |
|---|---|---|
| `db.Exec(sql, args...)` | Comandos que **não retornam linhas**: `CREATE`, `INSERT`, `UPDATE`, `DELETE` | `sql.Result`, `error` |
| `db.QueryRow(sql, args...)` | `SELECT` que retorna **uma linha** | `*sql.Row` (ler com `.Scan`) |
| `db.Query(sql, args...)` | `SELECT` que retorna **várias linhas** | `*sql.Rows`, `error` |

O `sql.Result` do `Exec` oferece:

- `LastInsertId()`: id da linha inserida.
- `RowsAffected()`: quantas linhas foram alteradas.

---

## 5. Criar tabelas

```sql
CREATE TABLE IF NOT EXISTS users (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS posts (
    id      INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    title   TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

| Trecho | Significado |
|---|---|
| `INTEGER PRIMARY KEY` | No SQLite, vira id automático. |
| `NOT NULL` | Campo obrigatório. |
| `FOREIGN KEY ... REFERENCES` | Liga `user_id` a um `id` existente em `users`. |
| `IF NOT EXISTS` | Não dá erro se a tabela já existir. |

Em Go:

```go
schema := `
CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
`
if _, err := db.Exec(schema); err != nil {
    log.Fatalf("erro no schema: %v", err)
}
```

> Raw strings (entre crases `` ` ``) permitem SQL em várias linhas. **Não esqueça de fechar a crase.**

---

## 6. Inserir dados

Um registro:

```go
res, err := db.Exec("INSERT INTO users (name) VALUES (?)", "Ana")
if err != nil {
    log.Fatal(err)
}
id, _ := res.LastInsertId()
fmt.Println("inserido com id:", id)
```

Vários registros com loop:

```go
nomes := []string{"Ana", "Bruno", "Carla"}
for _, nome := range nomes {
    if _, err := db.Exec("INSERT INTO users (name) VALUES (?)", nome); err != nil {
        log.Fatal(err)
    }
}
```

Várias colunas: os `?` seguem a ordem das colunas.

```go
db.Exec("INSERT INTO posts (user_id, title) VALUES (?, ?)", 1, "Meu primeiro post")
```

### Sempre use `?`, nunca concatene

```go
// ✅ Certo
db.Exec("INSERT INTO users (name) VALUES (?)", nome)

// ❌ Errado: abre brecha para SQL injection
db.Exec("INSERT INTO users (name) VALUES ('" + nome + "')")
```

---

## 7. Ler dados

### Uma linha: `QueryRow` + `Scan`

```go
var name string
err := db.QueryRow("SELECT name FROM users WHERE id = ?", 1).Scan(&name)
if err == sql.ErrNoRows {
    fmt.Println("não encontrado")
} else if err != nil {
    log.Fatal(err)
}
```

O `Scan` copia cada coluna para uma variável **na mesma ordem do SELECT** e recebe **ponteiros** (`&`).

### Várias linhas: `Query` + loop

```go
type User struct {
    ID   int
    Name string
}

rows, err := db.Query("SELECT id, name FROM users")
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

var users []User
for rows.Next() {
    var u User
    if err := rows.Scan(&u.ID, &u.Name); err != nil {
        log.Fatal(err)
    }
    users = append(users, u)
}
if err := rows.Err(); err != nil {
    log.Fatal(err)
}
```

Checklist do `Query`:

- [ ] `defer rows.Close()`: libera a conexão.
- [ ] `Scan` com `&` e na ordem das colunas.
- [ ] `rows.Err()` depois do loop.

### Padrão recomendado: funções que retornam `error`

```go
func listUsers(db *sql.DB) ([]User, error) {
    rows, err := db.Query("SELECT id, name FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name); err != nil {
            return nil, err
        }
        users = append(users, u)
    }
    return users, rows.Err()
}
```

Quem decide encerrar o programa é o `main`, não as funções auxiliares.

---

## 8. Atualizar e apagar

```go
res, err := db.Exec("UPDATE users SET name = ? WHERE id = ?", "Gustavo Caris", 1)
if err != nil {
    log.Fatal(err)
}
n, _ := res.RowsAffected() // 0 = nenhum registro com esse id

db.Exec("DELETE FROM users WHERE id = ?", 2)
```

> ⚠️ `UPDATE` ou `DELETE` **sem `WHERE`** afeta a tabela inteira.

---

## 9. Juntar tabelas (JOIN)

```sql
SELECT users.name, posts.title
FROM posts
JOIN users ON users.id = posts.user_id;
```

Em Go é um `Query` normal:

```go
rows, err := db.Query(`
    SELECT users.name, posts.title
    FROM posts
    JOIN users ON users.id = posts.user_id
`)
// ...
var nome, titulo string
rows.Scan(&nome, &titulo)
```

---

## 10. Executar e visualizar

### Rodar o programa

```bash
cd 04-integration-db/golang
go run .               # roda todos os .go do pacote
go run database.go     # roda só um arquivo
go build -o app . && ./app   # gera um executável
```

A primeira compilação demora mais porque o driver mattn compila o SQLite em C. Depois fica em cache.

### Ver os dados pelo terminal

```bash
sqlite3 test.db                                   # abre o prompt interativo
sqlite3 -header -column test.db "SELECT * FROM users;"   # consulta direta
```

Comandos úteis dentro do prompt `sqlite>`:

| Comando | O que faz |
|---|---|
| `.tables` | Lista as tabelas |
| `.schema users` | Mostra o `CREATE TABLE` |
| `.headers on` | Mostra o nome das colunas |
| `.mode column` | Saída em formato de tabela |
| `SELECT * FROM users;` | Consulta (termine com `;`) |
| `.quit` | Sai |

> ⚠️ Se rodar `sqlite3 arquivo.db` numa pasta onde ele não existe, o SQLite **cria um banco vazio novo**. Abra sempre da pasta certa.

### Ver os dados pela extensão SQLite Viewer (VS Code)

1. Rode o programa para criar o `.db`.
2. Clique no arquivo `.db` no explorador do VS Code.
3. Depois de rodar o programa de novo, feche e reabra o arquivo para atualizar.

### Dica de estudo

Teste o SQL primeiro no `sqlite3`. Quando funcionar, leve para o `db.Exec` / `db.Query`. Assim você separa erro de SQL de erro de Go.

### Testes automatizados

Crie `database_test.go` com funções `func TestAlgo(t *testing.T)` e rode:

```bash
go test ./...
```

Nos testes, use um banco em memória para não mexer no arquivo real:

```go
db, err := sql.Open("sqlite3", ":memory:")
```

---

## 11. Erros comuns

| Erro | Causa | Solução |
|---|---|---|
| `string not terminated` | Raw string sem a crase de fechamento | Feche com `` ` `` |
| `declared and not used: x` | Variável local nunca usada | Use a variável ou remova; em Go isso é erro de compilação |
| `sql: unknown driver "sqlite3" (forgotten import?)` | Driver não importado ou nome diferente | Adicione `_ "github.com/mattn/go-sqlite3"` e confira o nome |
| `no such table: users` | Tabela não criada ou banco aberto no caminho errado | Rode o `CREATE TABLE` e confira a pasta |
| Dados "somem" a cada execução | `DELETE FROM users;` no script | Remova o `DELETE` se quiser acumular dados |
| `sql.ErrNoRows` | `QueryRow` não encontrou nenhuma linha | Trate como "não encontrado" |

### Sobre `log.Fatal`

`log.Fatal` chama `os.Exit(1)` imediatamente e **não executa os `defer`**. Em scripts pequenos tudo bem; em código maior, retorne o `error` e deixe o `main` decidir.

---

## 12. Exercícios sugeridos

1. Remover o `DELETE` e inserir vários usuários com um loop.
2. Escrever `listUsers(db *sql.DB) ([]User, error)` com `Query`.
3. Escrever `getUserByID(db *sql.DB, id int) (User, error)` com `QueryRow`, tratando `sql.ErrNoRows`.
4. Criar `updateUserName` e `deleteUser`, verificando `RowsAffected()`.
5. Criar a tabela `posts`, ativar `_foreign_keys=on` e fazer o `JOIN`.
6. Escrever um teste em `database_test.go` usando `:memory:`.
