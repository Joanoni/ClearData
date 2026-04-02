<message_metadata>
from: user
to: apd-project-manager
subject: Sidebar improvements
</message_metadata>

<message_body>

1. Verifique qual a branch atual e salve na variável `{{CURRENT_BRANCH}}`.
2. Listar todas as mudanças feitas na branch atual.
3. Pense em uma mensagem em inglês para o commit e salve na variável `{{COMMIT_MESSAGE}}`.
4. Pense em uma mensagem em inglês para o merge da branch atual na main e salve na variável `{{MERGE_MESSAGE}}`.
5. Adicione um arquivo .gitkeep em todas as pastas vazias.
6. Preencha o `agent_framework/registry/shared/workspace/tools/shared/git_flow/input.json`.
7. Rode o `agent_framework/registry/shared/workspace/tools/shared/git_flow/main.py`.
8. Analise as respostas da tool.
9. Fim.

</message_body>
