package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mongo-agent/internal/collector"
	"os"
	"time"
)

func main() {
	log.Printf("Iniciando o agente de monitoramento...")

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Printf("Variável de ambiente MONGO_URI não definida. Usando valor padrão")
		uri = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---- Injeção de dependencia ----

	collectorService, err := collector.NewMongoCollector(ctx, uri)

	if err != nil {
		log.Fatalf("Erro ao inicializar o coletor: %v", err)
	}

	defer collectorService.Close(ctx)

	log.Printf("Coletor inicializado com sucesso.")

	collectionInterval := 10 * time.Second
	ticker := time.NewTicker(collectionInterval)
	defer ticker.Stop()

	log.Printf("Iniciando a coleta de métricas a cada %s...\n", collectionInterval)

	for range ticker.C {
		collectCtx, collectCancel := context.WithTimeout(context.Background(), 5*time.Second)

		metrics, err := collectorService.Collect(collectCtx)
		if err != nil {
			log.Printf("ERRO: Falha ao coletar métricas: %v", err)
			collectCancel()
			continue
		}
		collectCancel()

		jsonData, err := json.MarshalIndent(metrics, "", "  ")
		if err != nil {
			log.Printf("ERRO: Falha ao converter métricas para JSON: %v", err)
			continue
		}

		fmt.Println(string(jsonData))
	}
}
