# Moleniuk • WhatsApp Admin

Painel de administração da WhatsApp Bot API (Go). Next.js 16 · React 19 · Tailwind 4 · shadcn/ui.
Tema escuro baseado nas cores da logo (azul `#1E7BFF` e laranja `#FF9A1F`).

## Como roda em produção

O painel é compilado como **site estático** (`output: "export"`) e servido pela própria API Go, na mesma porta.
O `Dockerfile` da raiz faz isso sozinho: compila o painel, compila a API e copia `out/` para `/app/web`.

Para servir sem Docker:

```bash
pnpm install
pnpm build                     # gera web/out/
cd .. && go run ./cmd/api      # a API serve web/out em http://localhost:8080/
```

## Desenvolvimento

Rode a API Go (porta 8080) e, em outro terminal:

```bash
cp .env.example .env.local     # BOT_API_URL=http://localhost:8080
pnpm install
pnpm dev                       # http://localhost:3000
```

No `pnpm dev`, as chamadas para `/api/v1/*`, `/auth/*` e `/health` são repassadas para `BOT_API_URL`
(rewrites que só existem em desenvolvimento). Para acessar por HTTP local, rode a API com `ADMIN_COOKIE_SECURE=false`.

## Como funciona

- **Login:** `POST /auth/login` com o token da API (`API_TOKEN`) e a chave do tenant. A API cria um cookie de sessão
  `httpOnly` assinado; o token não fica guardado no navegador.
- **Chamadas:** o painel chama `/api/v1/*` direto (mesma origem), autenticado pelo cookie.
- **Sessão selecionada:** mensagens, conversas e webhooks enviam a chave da sessão escolhida em
  `X-WhatsApp-Session-Key`; a listagem de sessões usa a chave do tenant.

## Telas

Dashboard · Sessões (criar, QR code com acompanhamento, desconectar, excluir) · Enviar mensagens (texto, imagem/arquivo,
áudio, vídeo, enquete, evento) · Conversas (contatos, histórico, mídia) · Webhooks (CRUD, eventos, headers, logs) ·
Sistema (saúde e versão do WhatsApp Web, com atualização forçada).

## Limitações conhecidas

- O WebSocket de tempo real (`/api/v1/ws`) não é usado: o painel atualiza por polling (conversas a cada 8 s, sessões a cada 15 s).
- A API trata o tenant como a própria chave informada; quem tem o token da API acessa qualquer tenant.
  Proteja o painel e o token adequadamente.
