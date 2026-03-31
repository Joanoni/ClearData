<message_metadata>
from: apd-project-manager
to: user
subject: config.json gerado para Ativos_TI_V5.xlsx + .gitignore criado
</message_metadata>

<message_body>

## Entregáveis

### 1. [`config.json`](config.json) — atualizado

Mapeado a partir da análise de [`Ativos_TI_V5.xlsx`](Ativos_TI_V5.xlsx) com as 3 sheets solicitadas:

| Sheet | `data_start_row` | `data_start_column` | Chave Primária |
|---|---|---|---|
| `SEM PATRIMONIO` | 4 | A | `Patrimonio` (col E, índice 5) |
| `DESATIVADOS` | 4 | E | `Patrimonio` (1ª col da faixa) |
| `EQUIP. ATIVOS` | 5 | A | `Patrimonio` (col C, índice 3) |

**Decisões de mapeamento de tipos:**

- `Patrimonio` → `text`, `is_primary_key: true`, `is_required: true`
- `Tipo` → `select` com opções: NOTEBOOK, DESKTOP, MONITOR, IMPRESSORA, SCANNER, PROJETOR, SWITCH, ALL IN ONE, NAS, OUTROS (+ VC INDUS na sheet EQUIP. ATIVOS)
- `STATUS` → `select` com opções específicas por sheet (USADO, NOVO, ESTOQUE, DESCARTE, ROUBADO, EXTRAVIADO, VENDIDO, DOAÇÃO, HOME OFFICE, RESERVADO)
- `S.O` → `select` com opções: W7, W8.1, W10, W11, FREEBSD, PFSENSE, OUTROS
- `Data retirada` e `Ultima formatação` → `date` com `date_format: "YYYY-MM-DD"`
- Campos de controle interno (fusion, fusion 2020, Admin local, Inventario, Acronis, AV sophos, REPARO, Filial de compra) → `text`, `show_in_list: false`
- Campos visíveis na listagem (`show_in_list: true`): Patrimonio, Tipo, Marca, Modelo, Serial, Departamento, Usuário, STATUS, LOCAL DE USO

### 2. [`src/.gitignore`](src/.gitignore) — criado

Cobre:
- **Backend Go**: binários compilados, `*.exe`, `vendor/`, `tmp/` (Air), `.env`, `planilha_alvo.xlsx` (gerada pelo seed)
- **Frontend Node/React/Vite**: `node_modules/`, `dist/`, `build/`, `.vite/`, `.env.*`, caches ESLint/TypeScript
- **Geral**: artefatos de OS (`.DS_Store`, `Thumbs.db`) e editores (`.idea/`, `*.swp`)

</message_body>
