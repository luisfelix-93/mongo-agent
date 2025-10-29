# Agente de Monitoramento MongoDB

Este é um simples agente de monitoramento para o MongoDB, escrito em Go. O agente coleta métricas da sua instância do MongoDB e as imprime no console em formato JSON.

## Métricas Coletadas

O agente coleta as seguintes métricas:

*   `timestamp`: O timestamp de quando as métricas foram coletadas.
*   `current_connections`: O número de conexões ativas com o MongoDB.
*   `resident_memory_mb`: A quantidade de memória residente usada pelo MongoDB em megabytes.

## Instalação

Para executar o agente, você precisa ter o Go instalado.

1.  Clone o repositório:
    ```sh
    git clone https://github.com/luisfelix-93/mongo-agent.git
    ```
2.  Navegue até o diretório do projeto:
    ```sh
    cd mongo-agent
    ```
3.  Instale as dependências:
    ```sh
    go mod tidy
    ```

## Uso

Para iniciar o agente, execute o seguinte comando:

```sh
go run cmd/agent/main.go
```

Por padrão, o agente tentará se conectar a uma instância do MongoDB em `mongodb://localhost:27017`. Você pode especificar um URI de conexão diferente definindo a variável de ambiente `MONGO_URI`:

```sh
MONGO_URI="mongodb://seu-host:seu-port" go run cmd/agent/main.go
```

O agente coletará métricas a cada 10 segundos e as imprimirá no console.

## Contribuição

Contribuições são bem-vindas! Sinta-se à vontade para abrir um pull request ou criar uma issue.

## Licença

Este projeto está licenciado sob a Licença MIT.
