<message_metadata>
from: apd-project-manager
to: user
subject: Phase 13 Complete — Change Password feature delivered
</message_metadata>

<message_body>

## Phase 13: Change Password — Entregue ✅

### O que foi implementado

**Backend** — [`src/backend/handlers/auth.go`](src/backend/handlers/auth.go:31)
- Novo endpoint `POST /api/auth/change-password` (JWT obrigatório)
- Valida `current_password` e `new_password` no corpo da requisição
- Verifica a senha atual do usuário autenticado antes de alterar
- Reescreve apenas a linha do usuário em [`ClearData/login.txt`](ClearData/login.txt), preservando todos os outros usuários
- Respostas: `200` sucesso · `400` campos vazios · `401` senha atual incorreta · `500` erro de I/O

**Frontend** — [`src/frontend/src/pages/ChangePasswordPage.jsx`](src/frontend/src/pages/ChangePasswordPage.jsx)
- Página "🔑 Alterar Senha" acessível via sidebar
- Três campos: Senha Atual, Nova Senha, Confirmar Nova Senha
- Validação client-side: campos obrigatórios + confirmação deve coincidir
- Banner verde "Senha alterada com sucesso!" + limpeza dos campos ao salvar
- Banner vermelho com a mensagem de erro da API em caso de falha
- Botão com estado de carregamento ("Alterando...")
- Link "← Voltar" para a home
- **Não faz logout** após troca de senha bem-sucedida

**Correção em [`src/frontend/src/api/client.js`](src/frontend/src/api/client.js:27)**
- O interceptor de 401 agora respeita a flag `skipAuthRedirect: true` — evita que uma senha atual incorreta (401 legítimo) redirecione o usuário para o login

### Como testar

1. Reinicie o servidor: execute `cleardata_server.exe` na raiz do projeto
2. Acesse `http://localhost:8080` e faça login
3. Clique em **🔑 Alterar Senha** na sidebar
4. Informe a senha atual, a nova senha e a confirmação
5. Clique em **Alterar Senha** — o banner verde confirma o sucesso
6. Faça logout e tente logar com a nova senha para confirmar

### Builds
- `npm run build` — ✅ exit 0 (99 módulos, 1.61s)
- `go build -o cleardata_server.exe` — ✅ exit 0

</message_body>
