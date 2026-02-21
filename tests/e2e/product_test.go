package e2e

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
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
	cp_spanner "github.com/kaybee/catalog-proj/pkg/commitplan/drivers/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

func TestProductLifecycleFlow(t *testing.T) {
	ctx := context.Background()
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		_ = os.Setenv("SPANNER_EMULATOR_HOST", "localhost:9010")
	}

	spannerDSN := os.Getenv("SPANNER_DSN")
	if spannerDSN == "" {
		spannerDSN = "projects/local-project/instances/local-instance/databases/local-db"
	}

	client, err := spanner.NewClient(ctx, spannerDSN, option.WithoutAuthentication())
	require.NoError(t, err)
	defer client.Close()

	// Setup components
	mProduct := m_product.NewModel()
	mOutbox := m_outbox.NewModel()
	productRepo := repo.NewProductRepo(mProduct)
	outboxRepo := repo.NewOutboxRepo(mOutbox)
	readModel := repo.NewProductReadModel(client)
	committerDriver := cp_spanner.NewDriver(client)
	pCommitter := committer.NewProductCommitter(committerDriver)
	mockClock := &clock.StaticClock{Time: time.Now().Truncate(time.Second)}

	createUC := create_product.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter)
	updateUC := update_product.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)
	applyDiscountUC := apply_discount.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)

	// 1. Create Product
	pReq := create_product.Request{
		Name:        "Test Product",
		Description: "Detailed Description",
		Category:    "Electronics",
		BasePrice:   domain.NewMoney(1000, 1), // $1000.00
	}
	pID, err := createUC.Execute(ctx, pReq)
	require.NoError(t, err)
	assert.NotEmpty(t, pID)

	// Verify creation and outbox
	dto, err := readModel.GetProduct(ctx, pID)
	require.NoError(t, err)
	assert.Equal(t, pReq.Name, dto.Name)
	assert.Equal(t, "1000.00", dto.BasePrice.String)
	assert.Equal(t, "INACTIVE", dto.Status)

	verifyOutboxEvent(t, client, pID, "product.created")

	// 2. Update Product
	uReq := update_product.Request{
		ID:          pID,
		Name:        "Updated Name",
		Description: "Updated Description",
		Category:    "Tech",
	}
	err = updateUC.Execute(ctx, uReq)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.Equal(t, uReq.Name, dto.Name)
	assert.Equal(t, uReq.Category, dto.Category)
	verifyOutboxEvent(t, client, pID, "product.updated")

	// 3. Apply Discount (Must fail because product is INACTIVE)
	dReq := apply_discount.Request{
		ProductID:  pID,
		Percentage: big.NewRat(20, 100), // 20%
		StartDate:  mockClock.Time.Add(-time.Hour),
		EndDate:    mockClock.Time.Add(time.Hour),
	}
	err = applyDiscountUC.Execute(ctx, dReq)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)

	// 4. Activate Product
	activateUC := activate_product.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)
	err = activateUC.Execute(ctx, pID)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.Equal(t, "ACTIVE", dto.Status)
	verifyOutboxEvent(t, client, pID, "product.activated")

	// 5. Apply Discount (Should work now)
	err = applyDiscountUC.Execute(ctx, dReq)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.NotNil(t, dto.Discount)
	assert.Equal(t, "800.00", dto.EffectivePrice.String)
	verifyOutboxEvent(t, client, pID, "product.discount_applied")

	// 6. Remove Discount
	removeDiscountUC := remove_discount.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)
	err = removeDiscountUC.Execute(ctx, pID)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.Nil(t, dto.Discount)
	assert.Equal(t, "1000.00", dto.EffectivePrice.String)
	verifyOutboxEvent(t, client, pID, "product.discount_removed")

	// 7. List Products (While Active)
	dtos, _, err := readModel.ListProducts(ctx, "Tech", 10, "")
	require.NoError(t, err)
	found := false
	for _, d := range dtos {
		if d.ID == pID {
			found = true
			break
		}
	}
	assert.True(t, found)

	// 8. Deactivate
	deactivateUC := deactivate_product.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)
	err = deactivateUC.Execute(ctx, pID)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.Equal(t, "INACTIVE", dto.Status)
	verifyOutboxEvent(t, client, pID, "product.deactivated")

	// 9. List Products (Should NOT be found now)
	dtos, _, err = readModel.ListProducts(ctx, "Tech", 10, "")
	require.NoError(t, err)
	found = false
	for _, d := range dtos {
		if d.ID == pID {
			found = true
			break
		}
	}
	assert.False(t, found)

	// 9. Archive
	archiveUC := archive_product.NewInteractor(mockClock, productRepo, outboxRepo, pCommitter, readModel)
	err = archiveUC.Execute(ctx, pID)
	require.NoError(t, err)

	dto, _ = readModel.GetProduct(ctx, pID)
	assert.Equal(t, "ARCHIVED", dto.Status)
	verifyOutboxEvent(t, client, pID, "product.archived")
}

func verifyOutboxEvent(t *testing.T, client *spanner.Client, aggregateID string, eventType string) {
	stmt := spanner.NewStatement("SELECT event_type FROM outbox_events WHERE aggregate_id = @id AND event_type = @type")
	stmt.Params["id"] = aggregateID
	stmt.Params["type"] = eventType
	iter := client.Single().Query(context.Background(), stmt)
	defer iter.Stop()
	_, err := iter.Next()
	assert.NoError(t, err, "Event %s not found in outbox for aggregate %s", eventType, aggregateID)
}

func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []string {
	stmt := spanner.NewStatement("SELECT event_type FROM outbox_events WHERE aggregate_id = @id")
	stmt.Params["id"] = aggregateID
	iter := client.Single().Query(context.Background(), stmt)
	defer iter.Stop()
	var events []string
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		require.NoError(t, err)
		var et string
		err = row.Column(0, &et)
		require.NoError(t, err)
		events = append(events, et)
	}
	return events
}
