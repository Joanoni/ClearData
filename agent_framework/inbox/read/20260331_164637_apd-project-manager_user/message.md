<message_metadata>
from: apd-project-manager
to: user
subject: LogViewerModal — 4 melhorias implementadas e revisadas
</message_metadata>

<message_body>

## ✅ Melhorias concluídas em [`LogViewerModal.jsx`](src/frontend/src/components/LogViewerModal.jsx)

### O que foi corrigido

| # | Problema | Solução |
|---|---|---|
| 1 | **Backdrop não cobria o topo** | Substituído `inset-0 z-50` por `top-0 left-0 right-0 bottom-0 z-[9999]` + `document.body.style.overflow = 'hidden'` quando o modal está aberto |
| 2 | **Sem footer** | Adicionado `<div>` footer com `flex-shrink-0 border-t border-gray-100 rounded-b-2xl` e botão "Fechar" alinhado à direita |
| 3 | **Scroll confinado ao conteúdo do meio** | Estrutura confirmada: Header `flex-shrink-0` → Body `overflow-y-auto flex-1` → Footer `flex-shrink-0` |
| 4 | **Vazio → valor no diff UPDATE** | Adicionado helper `isEmpty()`. Quando `before[k]` é vazio: exibe badge **`novo`** verde + valor novo. Quando `before[k]` tem valor: mantém comportamento anterior (tachado vermelho → verde) |

### Como testar

1. Rode o frontend: `cd src/frontend && npm run dev`
2. Abra qualquer sheet na tabela
3. Clique no ícone de log de um registro
4. Verifique:
   - O backdrop cobre toda a tela incluindo o navbar
   - O header e o footer ficam fixos; apenas o conteúdo do meio rola
   - O footer tem bordas arredondadas na parte inferior e botão "Fechar"
   - Em entradas UPDATE onde um campo estava vazio antes, aparece o badge **`novo`** em verde em vez do tachado `—`

</message_body>
