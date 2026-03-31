<message_metadata>
from: apd-project-manager
to: user
subject: Enhancement complete — LogViewerModal UPDATE diff view
</message_metadata>

<message_body>

## O que foi feito

O modal de logs foi atualizado em [`src/frontend/src/components/LogViewerModal.jsx`](src/frontend/src/components/LogViewerModal.jsx).

## Comportamento anterior

Para entradas `UPDATE`, o modal exibia dois blocos completos — **Before** e **After** — com todos os campos do registro, mesmo os que não mudaram.

## Comportamento novo

Para entradas `UPDATE`, o modal agora exibe apenas uma seção **"Alterações"** com as linhas que realmente mudaram:

| Campo | Valor antigo | → | Valor novo |
|---|---|---|---|
| `nome` | ~~João~~ (vermelho) | → | Maria (verde) |

- Se nenhum campo mudou → exibe `"Nenhuma alteração detectada."` em cinza itálico.
- Entradas `CREATE` e `DELETE` continuam exibindo os blocos Before/After completos, sem alteração.

## Como testar

1. Abra o frontend (`npm run dev` em `src/frontend/`)
2. Edite qualquer registro em uma planilha
3. Clique no ícone de logs na coluna de ações
4. A entrada `UPDATE` deve mostrar apenas os campos que foram alterados, com o valor antigo em vermelho/riscado e o novo em verde

</message_body>
