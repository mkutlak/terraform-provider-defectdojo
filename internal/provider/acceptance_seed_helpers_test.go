package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// seededLocation captures the ids and attributes of a URL location seeded via
// seedUrlLocationWithProduct, along with the product and location-product
// link it was seeded under.
type seededLocation struct {
	ProductId  int
	LocationId int
	LinkId     int
	Host       string
	Protocol   string
	Path       string
	Port       int
}

// seedUrlLocationWithProduct seeds a product, a URL location, and a link
// between them through the live DefectDojo API:
//
//  1. POST /api/v2/products/          - a product to attach the location to
//  2. POST /api/v2/url/               - a URL location (subtype of Location)
//  3. POST /api/v2/location/products/ - link the location to the product
//
// prefix is combined with uniqueId() to derive unique product name and host
// values. Cleanup of all three seeded objects is registered via t.Cleanup, in
// reverse creation order (link, then location, then product).
func seedUrlLocationWithProduct(t *testing.T, ctx context.Context, client *dd.ClientWithResponses, prefix string) seededLocation {
	t.Helper()

	// 1. Seed a product (product type 1 ships with the test instance and is
	// relied on by the other acceptance tests too).
	prodResp, err := client.ProductsCreateWithResponse(ctx, dd.ProductsCreateJSONRequestBody{
		Name:        fmt.Sprintf("%s-%s", prefix, uniqueId()),
		Description: "endpoint data source acceptance test",
		ProdType:    1,
	})
	if err != nil {
		t.Fatalf("error creating seed product: %v", err)
	}
	if prodResp.JSON201 == nil || prodResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed product: %d\n%s", prodResp.StatusCode(), prodResp.Body)
	}
	productId := *prodResp.JSON201.Id
	t.Cleanup(func() {
		resp, err := client.ProductsDestroy(ctx, productId)
		if err != nil {
			t.Errorf("cleanup: error deleting seed product %d: %v", productId, err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
			t.Errorf("cleanup: unexpected status %d deleting seed product %d", resp.StatusCode, productId)
		}
	})

	// 2. Seed a URL location.
	host := fmt.Sprintf("%s-%s.example.com", prefix, uniqueId())
	protocol := "https"
	port := 8443
	path := "tf-acc"
	urlResp, err := client.UrlCreateWithResponse(ctx, dd.UrlCreateJSONRequestBody{
		Host:     host,
		Protocol: &protocol,
		Port:     &port,
		Path:     &path,
	})
	if err != nil {
		t.Fatalf("error creating seed url location: %v", err)
	}
	if urlResp.JSON201 == nil || urlResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed url location: %d\n%s", urlResp.StatusCode(), urlResp.Body)
	}
	locationId := *urlResp.JSON201.Id
	t.Cleanup(func() {
		resp, err := client.UrlDestroy(ctx, locationId)
		if err != nil {
			t.Errorf("cleanup: error deleting seed url location %d: %v", locationId, err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
			t.Errorf("cleanup: unexpected status %d deleting seed url location %d", resp.StatusCode, locationId)
		}
	})

	// 3. Link the location to the product; the pair is what the legacy
	// endpoints API projects.
	linkResp, err := client.LocationProductsCreateWithResponse(ctx, dd.LocationProductsCreateJSONRequestBody{
		Location: locationId,
		Product:  productId,
	})
	if err != nil {
		t.Fatalf("error linking seed location to product: %v", err)
	}
	if linkResp.JSON201 == nil || linkResp.JSON201.Id == nil {
		t.Fatalf("unexpected response linking seed location to product: %d\n%s", linkResp.StatusCode(), linkResp.Body)
	}
	linkId := *linkResp.JSON201.Id
	t.Cleanup(func() {
		resp, err := client.LocationProductsDestroy(ctx, linkId)
		if err != nil {
			t.Errorf("cleanup: error deleting seed location-product link %d: %v", linkId, err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
			t.Errorf("cleanup: unexpected status %d deleting seed location-product link %d", resp.StatusCode, linkId)
		}
	})

	return seededLocation{
		ProductId:  productId,
		LocationId: locationId,
		LinkId:     linkId,
		Host:       host,
		Protocol:   protocol,
		Path:       path,
		Port:       port,
	}
}

// seedFinding seeds a product, an engagement, a test and a finding through the
// live DefectDojo API, and returns the finding id. prefix is combined with
// uniqueId() to derive unique names. Cleanup deletes the product.
func seedFinding(t *testing.T, ctx context.Context, client *dd.ClientWithResponses, prefix string) int {
	t.Helper()

	prodResp, err := client.ProductsCreateWithResponse(ctx, dd.ProductsCreateJSONRequestBody{
		Name:        fmt.Sprintf("%s-%s", prefix, uniqueId()),
		Description: "finding seed for acceptance tests",
		ProdType:    1,
	})
	if err != nil {
		t.Fatalf("error creating seed product: %v", err)
	}
	if prodResp.JSON201 == nil || prodResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed product: %d\n%s", prodResp.StatusCode(), prodResp.Body)
	}
	productId := *prodResp.JSON201.Id
	// DefectDojo deletes the engagements, tests and findings of a product together with the product.
	t.Cleanup(func() {
		resp, err := client.ProductsDestroy(ctx, productId)
		if err != nil {
			t.Errorf("cleanup: error deleting seed product %d: %v", productId, err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
			t.Errorf("cleanup: unexpected status %d deleting seed product %d", resp.StatusCode, productId)
		}
	})

	now := time.Now().UTC()
	engResp, err := client.EngagementsCreateWithResponse(ctx, dd.EngagementsCreateJSONRequestBody{
		Product:     productId,
		TargetStart: openapi_types.Date{Time: now},
		TargetEnd:   openapi_types.Date{Time: now},
	})
	if err != nil {
		t.Fatalf("error creating seed engagement: %v", err)
	}
	if engResp.JSON201 == nil || engResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed engagement: %d\n%s", engResp.StatusCode(), engResp.Body)
	}

	testResp, err := client.TestsCreateWithResponse(ctx, dd.TestsCreateJSONRequestBody{
		Engagement:  *engResp.JSON201.Id,
		TestType:    1,
		TargetStart: now,
		TargetEnd:   now,
	})
	if err != nil {
		t.Fatalf("error creating seed test: %v", err)
	}
	if testResp.JSON201 == nil || testResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed test: %d\n%s", testResp.StatusCode(), testResp.Body)
	}

	findingResp, err := client.FindingsCreateWithResponse(ctx, dd.FindingsCreateJSONRequestBody{
		Test:              *testResp.JSON201.Id,
		FoundBy:           []int{1},
		Title:             fmt.Sprintf("%s-%s", prefix, uniqueId()),
		Description:       "finding seed for acceptance tests",
		Severity:          "High",
		NumericalSeverity: "S1",
		Active:            true,
		Verified:          true,
	})
	if err != nil {
		t.Fatalf("error creating seed finding: %v", err)
	}
	if findingResp.JSON201 == nil || findingResp.JSON201.Id == nil {
		t.Fatalf("unexpected response creating seed finding: %d\n%s", findingResp.StatusCode(), findingResp.Body)
	}
	return *findingResp.JSON201.Id
}

// testAccSeedFinding skips the test unless TF_ACC is set. Otherwise it seeds a finding with seedFinding and returns its id.
func testAccSeedFinding(t *testing.T, prefix string) int {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance test skipped unless TF_ACC is set (test seeds data via the live API)")
	}
	testAccPreCheck(t)

	ctx := context.Background()
	client, err := testAccClient(ctx)
	if err != nil {
		t.Fatalf("could not build API client for test seeding: %v", err)
	}
	return seedFinding(t, ctx, client, prefix)
}
