# CRUD de Usuários - Adicionando Persistência

Validate and manage user profiles in SQLite.

## Run locally

With Go 1.25 or newer, run `go test -race ./...` and `go run .`.

Use GET or POST on http://127.0.0.1:8080/users with JSON such as `{"first_name":"Alex","last_name":"Doe","biography":"Writes software and tests."}`. GET, PUT and DELETE use the item ID as a path segment. SQLite needs CGO and a C compiler.

## Project structure

The internal domain owns validation. Application services depend on a repository interface. Storage and HTTP packages implement the outer boundaries.

## Verification

Run `go test -race ./...` and `go vet ./...`.

<!-- fluxo -->
## Usuários em SQLite

Cadastre um perfil e procure o usuário pelo identificador. A edição e a exclusão atuam sobre o mesmo registro no SQLite.

### Regras de negócio

- Nome e sobrenome devem ter de 2 a 20 bytes cada. A biografia aceita de 20 a 450 bytes.
- Os perfis são gravados em `data.db`. Atualizar ou remover um ID inexistente retorna 404.

### Fluxo HTTP verificado

| Etapa | Ação | Requisição | HTTP |
| ---: | --- | --- | ---: |
| 1 | Criar registro | `POST /users` | 201 |
| 2 | Listar registros | `GET /users` | 200 |
| 3 | Consultar por ID | `GET /users/{id}` | 200 |
| 4 | Atualizar dados | `PUT /users/{id}` | 200 |
| 5 | Remover registro | `DELETE /users/{id}` | 204 |

### Swagger e exemplos

O [contrato OpenAPI](docs/fluxo/openapi.json) reúne as operações do exemplo e as respostas da execução local em `http://127.0.0.1:8080`.

<details>
<summary>Abrir o contrato no Swagger UI local</summary>

Na raiz do repositório, execute o comando abaixo e abra [o Swagger UI](http://127.0.0.1:8091). O contêiner serve a documentação. Inicie a aplicação separadamente para consultar as rotas. As chamadas pelo navegador dependem das permissões de origem da API.

```sh
docker run --rm -p 127.0.0.1:8091:8080 \
  -v "$PWD/docs/fluxo:/exemplos:ro" \
  -e SWAGGER_JSON=/exemplos/openapi.json swaggerapi/swagger-ui
```

</details>

**1. Swagger UI com as operações de usuários em sqlite**

![Swagger UI com as operações de usuários em sqlite](docs/fluxo/1.png)

**2. Criar registro no Swagger UI**

![Criar registro no Swagger UI](docs/fluxo/2.png)
<!-- /fluxo -->
