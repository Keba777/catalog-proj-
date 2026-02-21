package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/kaybee/catalog-proj/internal/app/product/repo"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/archive_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/update_product"
	"github.com/kaybee/catalog-proj/internal/models/m_outbox"
	"github.com/kaybee/catalog-proj/internal/models/m_product"
	"github.com/kaybee/catalog-proj/internal/pkg/clock"
	"github.com/kaybee/catalog-proj/internal/pkg/committer"
	grpc_product "github.com/kaybee/catalog-proj/internal/transport/grpc/product"
	cp_spanner "github.com/kaybee/catalog-proj/pkg/commitplan/drivers/spanner"
	pb "github.com/kaybee/catalog-proj/proto/product/v1"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}

	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		_ = os.Setenv("SPANNER_EMULATOR_HOST", "localhost:9010")
	}

	spannerDSN := os.Getenv("SPANNER_DSN")
	if spannerDSN == "" {
		spannerDSN = "projects/local-project/instances/local-instance/databases/local-db"
	}

	ctx := context.Background()
	client, err := spanner.NewClient(ctx, spannerDSN)
	if err != nil {
		log.Fatalf("Failed to create spanner client: %v", err)
	}
	defer client.Close()

	// Initialize components
	mProduct := m_product.NewModel()
	mOutbox := m_outbox.NewModel()

	productRepo := repo.NewProductRepo(mProduct)
	outboxRepo := repo.NewOutboxRepo(mOutbox)

	readModel := repo.NewProductReadModel(client)

	committerDriver := cp_spanner.NewDriver(client)
	pCommitter := committer.NewProductCommitter(committerDriver)
	realClock := &clock.RealClock{}

	// Handlers
	commands := grpc_product.CommandHandlers{
		CreateProduct:     create_product.NewInteractor(realClock, productRepo, outboxRepo, pCommitter),
		UpdateProduct:     update_product.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
		ApplyDiscount:     apply_discount.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
		ActivateProduct:   activate_product.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
		DeactivateProduct: deactivate_product.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
		RemoveDiscount:    remove_discount.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
		ArchiveProduct:    archive_product.NewInteractor(realClock, productRepo, outboxRepo, pCommitter, readModel),
	}

	// Server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterProductServiceServer(s, grpc_product.NewHandler(commands, readModel))
	reflection.Register(s)

	log.Printf("Server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
