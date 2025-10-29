package collector

import (
	"context"
	"fmt"
	"mongo-agent/internal/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoCollector struct {
	client *mongo.Client
}

func NewMongoCollector(ctx context.Context, uri string) (Service, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao MongoDB: %w", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("falha ao pingar no MongoDB: %w", err)
	}

	return &mongoCollector{client: client}, nil
}

func (mc *mongoCollector) Collect(ctx context.Context) (*domain.Metrics, error) {
	var serverStatus bson.M
	command := bson.D{{Key: "serverStatus", Value: 1}}

	err := mc.client.Database("admin").RunCommand(ctx, command).Decode(&serverStatus)
	if err != nil {
		return nil, fmt.Errorf("falha ao executar serverStatus: %w", err)
	}
	connections, ok := serverStatus["connections"].(bson.M)
	if !ok {
		return nil, fmt.Errorf("métrica 'connections' não encontrada")
	}
	currentConnections, ok := connections["current"].(int32)
	if !ok {
		return nil, fmt.Errorf("métrica 'connections.current' não encontrada")
	}

	mem, ok := serverStatus["mem"].(bson.M)
	if !ok {
		return nil, fmt.Errorf("métrica 'mem' não encontrada")
	}
	residentMemory, ok := mem["resident"].(int32)
	if !ok {
		return nil, fmt.Errorf("métrica 'mem.resident' não encontrada")
	}

	metrics := &domain.Metrics{
		Timestamp:          time.Now().UTC(),
		CurrentConnections: currentConnections,
		ResidentMemoryMB:   residentMemory,
	}

	return metrics, nil
}

func (mc *mongoCollector) Close(ctx context.Context) {
	if mc.client != nil {
		fmt.Println("Closing MongoDB connection...")
		mc.client.Disconnect(ctx)
	}
}
