# Rate Limiter em Go (IP e Token) + Redis

Este projeto implementa um **rate limiter** em Go para ser usado como **middleware** em um servidor HTTP (porta **8080**), com persistência em **Redis** e uma interface de *strategy* para trocar facilmente o mecanismo de armazenamento.

## Como funciona

### Estratégias suportadas

- **Por IP**: limita o número de requisições por segundo por endereço IP.
- **Por Token**: limita o número de requisições por segundo por token enviado no header:

```
API_KEY: <TOKEN>
```

**Regra de precedência:** se houver token e a estratégia de token estiver habilitada, o limiter usa o token (com regras específicas ou default). Caso não exista regra para o token e `TOKEN_DEFAULT_RPS=0`, ele cai para a regra de IP.

### Janela e bloqueio

- A janela de rate é **fixa de 1 segundo** (req/s).
- Ao exceder o limite dentro do segundo atual, o identificador (IP ou token) entra em **bloqueio** por `*_BLOCK_FOR`.
- Durante o bloqueio, o servidor responde:

- **HTTP 429**
- Corpo: `you have reached the maximum number of requests or actions allowed within a certain time frame`

Também é enviado `Retry-After` (segundos), indicando aproximadamente quanto falta para liberar.

### Redis e atomicidade

A verificação é **atômica** via **Lua script no Redis** (contador + chave de bloqueio), garantindo consistência mesmo com várias instâncias do app.

## Configuração (.env)

Crie um arquivo `.env` na raiz (veja `.env.example`).

Principais variáveis:

- `LIMIT_BY_IP=true|false`
- `LIMIT_BY_TOKEN=true|false`
- `IP_RPS=5`
- `IP_BLOCK_FOR=5m`
- `TOKEN_DEFAULT_RPS=0` (0 => só tokens definidos em `TOKEN_RULES` usam token; caso contrário, cai para IP)
- `TOKEN_DEFAULT_BLOCK_FOR=5m`
- `TOKEN_RULES=abc123=10,5m;vip=100,30s`
- `REDIS_ADDR=redis:6379`
- `REDIS_KEY_PREFIX=rl:`

## Subindo com Docker Compose

```bash
cp .env.example .env
docker compose up --build
```

Teste:

```bash
curl -i http://localhost:8080/ping
```

Com token:

```bash
curl -i -H "API_KEY: abc123" http://localhost:8080/ping
```

## Rodando local (sem docker)

Requer Redis rodando e `REDIS_ADDR=localhost:6379`.

```bash
cp .env.example .env
go test ./...
go run ./cmd/server
```

## Estrutura do código

- `internal/limiter`: regra de decisão (token > ip) e extração de IP
- `internal/middleware`: middleware HTTP que chama o limiter e retorna 429
- `internal/store/redisstore`: strategy Redis (persistência obrigatória do desafio)
- `internal/store/memorystore`: exemplo de strategy em memória (não usado no docker)
- `internal/config`: carrega variáveis de ambiente e faz parse de `TOKEN_RULES`

## Testes

- Usa `miniredis` para subir um Redis em memória durante os testes.
- Exemplos:
  - Token sobrescrevendo IP
  - Bloqueio respeitando `BLOCK_FOR`
  - Middleware retornando 429

# 🧪 Como testar o Rate Limiter

Esta seção descreve como validar o funcionamento do rate limiter, tanto manualmente quanto por meio de testes automatizados.

---

## 1️⃣ Testes manuais (via curl)

### ✅ Verificar se o serviço está ativo
```bash
curl http://localhost:8080/health
```

Resposta esperada:
```
ok
```

---

### 🔁 Teste de limitação por IP

Configuração no `.env`:
```env
IP_RPS=5
IP_BLOCK_FOR=1m
```

Execute o comando abaixo **6 vezes consecutivas**:

```bash
curl http://localhost:8080/ping
```

Resultado esperado:
- As **5 primeiras requisições** retornam `HTTP 200`
- A **6ª requisição** retorna `HTTP 429`

Corpo da resposta:
```
you have reached the maximum number of requests or actions allowed within a certain time frame
```

Header adicional:
```http
Retry-After: <segundos>
```

Após o tempo definido em `IP_BLOCK_FOR`, novas requisições voltam a ser permitidas.

---

### 🔑 Teste de limitação por Token (prioridade sobre IP)

Configuração no `.env`:
```env
TOKEN_RULES=abc123=3,1m
```

Execute o comando abaixo **4 vezes**:

```bash
curl -H "API_KEY: abc123" http://localhost:8080/ping
```

Resultado esperado:
- 3 primeiras requisições → `HTTP 200`
- 4ª requisição → `HTTP 429`

Mesmo que o IP permita mais requisições, a regra do **token é aplicada com prioridade**, conforme especificado no desafio.

---

### 🔄 Teste de fallback (token não configurado)

```bash
curl -H "API_KEY: token_invalido" http://localhost:8080/ping
```

Se a variável `TOKEN_DEFAULT_RPS=0`, o sistema ignora o token não configurado e aplica a regra de limitação por IP.

---

## 2️⃣ Teste de carga simples

```bash
for i in {1..10}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/ping
done
```

Exemplo de saída:
```
200
200
200
200
200
429
429
429
```

---

## 3️⃣ Testes automatizados

O projeto inclui testes automatizados que validam:

- Prioridade do token sobre o IP
- Bloqueio respeitando o tempo de expiração
- Retorno correto de HTTP 429 pelo middleware

Os testes utilizam **miniredis** (Redis em memória).

Para executar:
```bash
go test ./...
```

---

## ✔️ Conclusão

Os testes demonstram que o rate limiter atende aos requisitos propostos, funcionando corretamente sob diferentes cenários de carga e configuração.
