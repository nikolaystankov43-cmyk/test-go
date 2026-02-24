package e2e

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	deactivate_product "product-catalog-service/internal/app/product/usecases/deactivate_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	remove_discount "product-catalog-service/internal/app/product/usecases/remove_discount"
	"product-catalog-service/internal/app/product/domain"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/commitplan"
	commitplanspanner "product-catalog-service/internal/commitplan/spanner"
	"product-catalog-service/pkg/clock"
)

const testDB = "projects/test/instances/default/databases/product"

func TestProductCreationFlow(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := create_product.NewInteractor(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)},
		clock.System(),
	)
	getQuery := get_product.NewQuery(repo.NewProductReadModel(client, clock.System()))

	req := create_product.Request{
		Name:           "Test Product",
		Description:    "E2E test",
		Category:       "test",
		BasePriceNum:   1999,
		BasePriceDenom: 100,
	}
	productID, err := createCmd.Execute(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	p, err := getQuery.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "Test Product", p.Name)
	assert.Equal(t, "test", p.Category)
	assert.Equal(t, int64(1999), p.BasePriceNum)
	assert.Equal(t, int64(100), p.BasePriceDenom)
	assert.Equal(t, int64(1999), p.EffectivePriceNum)
	assert.Equal(t, int64(100), p.EffectivePriceDenom)

	events := getOutboxEvents(t, client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)
}

func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []struct{ EventType string } {
	ctx := context.Background()
	stmt := spanner.Statement{
		SQL:    "SELECT event_type FROM outbox_events WHERE aggregate_id = @aid ORDER BY created_at",
		Params: map[string]interface{}{"aid": aggregateID},
	}
	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()
	var out []struct{ EventType string }
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		require.NoError(t, err)
		var et string
		if err := row.Columns(&et); err != nil {
			t.Fatal(err)
		}
		out = append(out, struct{ EventType string }{EventType: et})
	}
	return out
}

func TestProductUpdateFlow(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := mustCreateUsecases(t, client)
	getQuery := get_product.NewQuery(repo.NewProductReadModel(client, clock.System()))
	updateCmd := update_product.NewInteractor(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)},
		clock.System(),
	)

	productID, err := createCmd.Execute(ctx, create_product.Request{
		Name: "Original", Description: "Desc", Category: "cat",
		BasePriceNum: 1000, BasePriceDenom: 1,
	})
	require.NoError(t, err)

	err = updateCmd.Execute(ctx, update_product.Request{
		ProductID: productID, Name: "Updated", Description: "New desc", Category: "cat2",
	})
	require.NoError(t, err)

	p, err := getQuery.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "Updated", p.Name)
	assert.Equal(t, "New desc", p.Description)
	assert.Equal(t, "cat2", p.Category)
}

func TestDiscountApplicationFlow(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := mustCreateUsecases(t, client)
	applyCmd := apply_discount.NewInteractor(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)},
		clock.System(),
	)
	getQuery := get_product.NewQuery(repo.NewProductReadModel(client, clock.System()))
	activateCmd := activate_product.NewInteractor(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)},
		clock.System(),
	)

	productID, err := createCmd.Execute(ctx, create_product.Request{
		Name: "Discounted", Description: "", Category: "cat",
		BasePriceNum: 10000, BasePriceDenom: 1, 
	})
	require.NoError(t, err)
	err = activateCmd.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	now := time.Now()
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)
	err = applyCmd.Execute(ctx, apply_discount.Request{
		ProductID: productID, Percent: 20, StartDate: start, EndDate: end,
	})
	require.NoError(t, err)

	p, err := getQuery.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, int64(8000), p.EffectivePriceNum)
	assert.Equal(t, int64(1), p.EffectivePriceDenom)
}

func TestActivateDeactivateFlow(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := mustCreateUsecases(t, client)
	activateCmd := activate_product.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)
	deactivateCmd := deactivate_product.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)
	getQuery := get_product.NewQuery(repo.NewProductReadModel(client, clock.System()))

	productID, err := createCmd.Execute(ctx, create_product.Request{
		Name: "Act", Description: "", Category: "c",
		BasePriceNum: 1, BasePriceDenom: 1,
	})
	require.NoError(t, err)

	err = activateCmd.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)
	p, _ := getQuery.Execute(ctx, productID)
	require.NotNil(t, p)
	assert.Equal(t, "active", p.Status)

	err = deactivateCmd.Execute(ctx, deactivate_product.Request{ProductID: productID})
	require.NoError(t, err)
	p, _ = getQuery.Execute(ctx, productID)
	require.NotNil(t, p)
	assert.Equal(t, "inactive", p.Status)
}

func TestBusinessRuleValidation(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := mustCreateUsecases(t, client)
	applyCmd := apply_discount.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)

	productID, err := createCmd.Execute(ctx, create_product.Request{
		Name: "Draft", Description: "", Category: "c",
		BasePriceNum: 1, BasePriceDenom: 1,
	})
	require.NoError(t, err)
	now := time.Now()
	err = applyCmd.Execute(ctx, apply_discount.Request{
		ProductID: productID, Percent: 10,
		StartDate: now.Add(-time.Hour), EndDate: now.Add(time.Hour),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestRemoveDiscountFlow(t *testing.T) {
	skipWithoutEmulator(t)
	ctx := context.Background()
	client := newSpannerClient(t, ctx)
	defer client.Close()

	createCmd := mustCreateUsecases(t, client)
	activateCmd := activate_product.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)
	applyCmd := apply_discount.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)
	removeCmd := remove_discount.NewInteractor(
		repo.NewProductRepo(client), repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)}, clock.System(),
	)
	getQuery := get_product.NewQuery(repo.NewProductReadModel(client, clock.System()))

	productID, err := createCmd.Execute(ctx, create_product.Request{
		Name: "R", Description: "", Category: "c",
		BasePriceNum: 100, BasePriceDenom: 1,
	})
	require.NoError(t, err)
	require.NoError(t, activateCmd.Execute(ctx, activate_product.Request{ProductID: productID}))
	now := time.Now()
	require.NoError(t, applyCmd.Execute(ctx, apply_discount.Request{
		ProductID: productID, Percent: 50, StartDate: now.Add(-time.Hour), EndDate: now.Add(time.Hour),
	}))
	p, _ := getQuery.Execute(ctx, productID)
	require.NotNil(t, p)
	assert.Equal(t, int64(50), p.EffectivePriceNum)

	require.NoError(t, removeCmd.Execute(ctx, remove_discount.Request{ProductID: productID}))
	p, _ = getQuery.Execute(ctx, productID)
	require.NotNil(t, p)
	assert.Equal(t, int64(100), p.EffectivePriceNum)
}

func TestConcurrentUpdates(t *testing.T) {
	t.Skip("optimistic locking not implemented")
}

func skipWithoutEmulator(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set; skipping E2E")
	}
}

func newSpannerClient(t *testing.T, ctx context.Context) *spanner.Client {
	client, err := spanner.NewClient(ctx, testDB)
	require.NoError(t, err)
	return client
}

func mustCreateUsecases(t *testing.T, client *spanner.Client) *create_product.Interactor {
	return create_product.NewInteractor(
		repo.NewProductRepo(client),
		repo.NewOutboxRepo(),
		&commitPlanApplier{driver: commitplanspanner.NewDriver(client)},
		clock.System(),
	)
}

type commitPlanApplier struct {
	driver *commitplanspanner.Driver
}

func (c *commitPlanApplier) Apply(ctx context.Context, plan *commitplan.Plan) error {
	return c.driver.Apply(ctx, plan)
}
