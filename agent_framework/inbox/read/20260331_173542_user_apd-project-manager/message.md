<message_metadata>
from: user
to: apd-project-manager
subject: Melhorias
</message_metadata>

<message_body>

quero que tenha uma pagina de inteligencia artificial, o usuario vai poder perguntar coisas sobre as planilhas.
o backend deve receber a mensagem e oferecer tools para a ia consultar dados na planilha.
adicione uma função para busca global, que busca um texto em todas as linhas, colunas e sheets configuradas.
quero que a IA só faça read, ainda não permita create, update ou delete.
quero que quando a IA for mostrar o resultado da sua busca, ela renderize após a mensagem, dentro do chat mesmo, uma tabela igual as tabelas de pagina de listar itens.
acho que passar o config.json para a IA como system prompt vai ajudar ela a entender o que tem em mãos, prepare tambem um system prompt para explicar o trabalho da IA.
faça a IA como uma camada de serviço que podemos trocar o provider.
comece com o provider anthropic, sonnet 4.6.

não quero nada em português no projeto, revise tudo.
não quero nada como váriavel de ambiente, faça tudo ir para um .env file.
faça uma entrada no .env para configurar a apikey da anthropic.


</message_body>
