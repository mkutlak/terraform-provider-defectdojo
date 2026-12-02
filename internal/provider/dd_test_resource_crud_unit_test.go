package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
	"gotest.tools/v3/assert"
)

// The tests in this file drive the terraformResource and terraformDatasource
// entry points directly against an httptest-backed client, rather than exercising populateDefectdojoResource
// and populateResourceData in isolation like the other unit tests do.
//
// That distinction is the whole point. The engine used to collect conversion
// diagnostics into a local `diags` that Create then overwrote with
// `diags = resp.State.Set(...)`, so the errors never reached the practitioner
// and the zero value was transmitted anyway. Because that defect lived in
// Create/Read/Update and not in the populate functions, no unit test that calls
// the populate functions directly can catch a regression of it - only a test
// that goes through the framework entry points can. See issue #23.

// newDDTestResourceForTest wires a ddTestResource to client and returns it with
// the null-valued Plan/State skeleton the framework itself builds before
// invoking a resource (compare fwserver.Server.CreateResource, which does
// tftypes.NewValue(req.ResourceSchema.Type().TerraformType(ctx), nil)).
//
// The resource is returned as a pointer because Create/Update/Delete have value
// receivers but Read has a pointer receiver; only *ddTestResource has all four
// in its method set.
func newDDTestResourceForTest(t *testing.T, ctx context.Context, client *dd.ClientWithResponses) (*ddTestResource, tfsdk.Plan, tfsdk.State) {
	t.Helper()

	r := &ddTestResource{
		terraformResource: terraformResource{
			typeName:     "defectdojo_test",
			dataProvider: ddTestDataProvider{},
			client:       client,
		},
	}

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	assert.Equal(t, schemaResp.Diagnostics.HasError(), false)

	nullRaw := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)

	return r,
		tfsdk.Plan{Schema: schemaResp.Schema, Raw: nullRaw},
		tfsdk.State{Schema: schemaResp.Schema, Raw: nullRaw}
}

// ddTestPlanData returns a fully-populated ddTestResourceData for Plan.Set.
// Every attribute needs a typed null - in particular Tags, whose zero value
// carries no element type and would be rejected against the schema's
// SetType{ElemType: StringType}.
func ddTestPlanData(id types.String, targetStart, targetEnd string) *ddTestResourceData {
	return &ddTestResourceData{
		Id:              id,
		TestType:        types.Int64Value(1),
		Engagement:      types.Int64Value(8),
		TargetStart:     types.StringValue(targetStart),
		TargetEnd:       types.StringValue(targetEnd),
		Title:           types.StringValue("SAST Scan"),
		Description:     types.StringNull(),
		Version:         types.StringNull(),
		BranchTag:       types.StringNull(),
		CommitHash:      types.StringNull(),
		BuildId:         types.StringNull(),
		PercentComplete: types.Int64Null(),
		Environment:     types.Int64Null(),
		Lead:            types.Int64Null(),
		ScanType:        types.StringNull(),
		Tags:            types.SetNull(types.StringType),
	}
}

// TestDDTestResourceCreateAcceptsDateOnlyTargets is the end-to-end regression
// test for issue #23: a date-only target_start must reach the API as a real
// instant, and must come back out of state as the literal the practitioner
// wrote. Before the fix the request carried 0001-01-01T00:00:00Z and state held
// null, which Terraform core rejected with "Provider produced inconsistent
// result after apply".
func TestDDTestResourceCreateAcceptsDateOnlyTargets(t *testing.T) {
	ctx := context.Background()

	var (
		mu      sync.Mutex
		gotBody dd.TestCreateRequest
		gotPath string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		gotPath = req.URL.Path
		if err := json.NewDecoder(req.Body).Decode(&gotBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		id := 25
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(dd.TestCreate{
			Id:          &id,
			TestType:    gotBody.TestType,
			Engagement:  gotBody.Engagement,
			TargetStart: gotBody.TargetStart,
			TargetEnd:   gotBody.TargetEnd,
			Title:       gotBody.Title,
		})
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, plan, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, plan.Set(ctx, ddTestPlanData(types.StringUnknown(), "2026-07-28", "2031-07-28")).HasError(), false)

	resp := &resource.CreateResponse{State: state}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Create: %v", resp.Diagnostics.Errors())
	}

	mu.Lock()
	defer mu.Unlock()

	assert.Equal(t, gotPath, "/api/v2/tests/")
	assert.Equal(t, gotBody.TargetStart.Format(time.RFC3339), "2026-07-28T00:00:00Z")
	assert.Equal(t, gotBody.TargetEnd.Format(time.RFC3339), "2031-07-28T00:00:00Z")

	var out ddTestResourceData
	assert.Equal(t, resp.State.Get(ctx, &out).HasError(), false)
	assert.Equal(t, out.Id.ValueString(), "25")
	assert.Equal(t, out.TargetStart.ValueString(), "2026-07-28")
	assert.Equal(t, out.TargetEnd.ValueString(), "2031-07-28")
}

// TestDDTestResourceCreateSurfacesConversionError covers the other half of the
// bug: an unparseable value must produce a diagnostic and must abort before any
// API call is made. Asserting the request count is the load-bearing part -
// previously the zero time was transmitted and the error was dropped on the
// floor.
func TestDDTestResourceCreateSurfacesConversionError(t *testing.T) {
	ctx := context.Background()

	var (
		mu       sync.Mutex
		requests int
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, plan, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, plan.Set(ctx, ddTestPlanData(types.StringUnknown(), "yesterday", "2031-07-28")).HasError(), false)

	resp := &resource.CreateResponse{State: state}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)

	assert.Equal(t, resp.Diagnostics.HasError(), true)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, requests, 0)

	detail := resp.Diagnostics.Errors()[0].Detail()
	assert.Assert(t, strings.Contains(detail, "target_start"), "diagnostic should name the attribute, got: %s", detail)
	assert.Assert(t, strings.Contains(detail, "yesterday"), "diagnostic should quote the bad value, got: %s", detail)
}

// TestDDTestResourceReadPreservesDateOnlyLiteral proves the refresh path does
// not reintroduce drift: prior state holding "2026-07-28" must survive a Read
// whose API response renders the same instant as "2026-07-28T00:00:00Z". Without
// preservation this would produce a perpetual diff.
func TestDDTestResourceReadPreservesDateOnlyLiteral(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, req.URL.Path, "/api/v2/tests/25/")

		id, engagement, title := 25, 8, "SAST Scan"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dd.Test{
			Id:          &id,
			TestType:    1,
			Engagement:  &engagement,
			Title:       &title,
			TargetStart: time.Date(2026, 7, 28, 0, 0, 0, 0, time.UTC),
			TargetEnd:   time.Date(2031, 7, 28, 0, 0, 0, 0, time.UTC),
		})
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, _, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, state.Set(ctx, ddTestPlanData(types.StringValue("25"), "2026-07-28", "2031-07-28")).HasError(), false)

	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Read: %v", resp.Diagnostics.Errors())
	}

	var out ddTestResourceData
	assert.Equal(t, resp.State.Get(ctx, &out).HasError(), false)
	assert.Equal(t, out.TargetStart.ValueString(), "2026-07-28")
	assert.Equal(t, out.TargetEnd.ValueString(), "2031-07-28")
}

// DefectDojo answers 404 for an object that was deleted outside Terraform.
func TestDDTestResourceDeleteAcceptsMissingObject(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, req.Method, http.MethodDelete)
		assert.Equal(t, req.URL.Path, "/api/v2/tests/25/")
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, _, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, state.Set(ctx, ddTestPlanData(types.StringValue("25"), "2026-07-28", "2031-07-28")).HasError(), false)

	resp := &resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Delete: %v", resp.Diagnostics.Errors())
	}
	assert.Equal(t, resp.State.Raw.IsNull(), true)
}

func TestDDTestResourceUpdate(t *testing.T) {
	ctx := context.Background()

	var (
		mu        sync.Mutex
		gotMethod string
		gotPath   string
		gotBody   dd.TestRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		gotMethod, gotPath = req.Method, req.URL.Path
		if err := json.NewDecoder(req.Body).Decode(&gotBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		id, engagement := 25, 8
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dd.Test{
			Id:          &id,
			TestType:    gotBody.TestType,
			Engagement:  &engagement,
			Title:       gotBody.Title,
			TargetStart: gotBody.TargetStart,
			TargetEnd:   gotBody.TargetEnd,
		})
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, plan, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, state.Set(ctx, ddTestPlanData(types.StringValue("25"), "2026-07-28", "2031-07-28")).HasError(), false)
	planData := ddTestPlanData(types.StringValue("25"), "2026-07-28", "2031-07-28")
	planData.Title = types.StringValue("DAST Scan")
	assert.Equal(t, plan.Set(ctx, planData).HasError(), false)

	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Update: %v", resp.Diagnostics.Errors())
	}

	mu.Lock()
	defer mu.Unlock()

	assert.Equal(t, gotMethod, http.MethodPut)
	assert.Equal(t, gotPath, "/api/v2/tests/25/")
	assert.Equal(t, *gotBody.Title, "DAST Scan")

	var out ddTestResourceData
	assert.Equal(t, resp.State.Get(ctx, &out).HasError(), false)
	assert.Equal(t, out.Id.ValueString(), "25")
	assert.Equal(t, out.Title.ValueString(), "DAST Scan")
	assert.Equal(t, out.TargetStart.ValueString(), "2026-07-28")
}

func TestDDTestResourceDelete(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, req.Method, http.MethodDelete)
		assert.Equal(t, req.URL.Path, "/api/v2/tests/25/")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, _, state := newDDTestResourceForTest(t, ctx, client)
	assert.Equal(t, state.Set(ctx, ddTestPlanData(types.StringValue("25"), "2026-07-28", "2031-07-28")).HasError(), false)

	resp := &resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Delete: %v", resp.Diagnostics.Errors())
	}
	assert.Equal(t, resp.State.Raw.IsNull(), true)
}

func TestDDTestResourceImportState(t *testing.T) {
	ctx := context.Background()

	r, _, state := newDDTestResourceForTest(t, ctx, nil)

	resp := &resource.ImportStateResponse{State: state}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "25"}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from ImportState: %v", resp.Diagnostics.Errors())
	}

	var id types.String
	assert.Equal(t, resp.State.GetAttribute(ctx, path.Root("id"), &id).HasError(), false)
	assert.Equal(t, id.ValueString(), "25")
}

// readDDTestDataSource reads test 25 through the data source from a server that answers with status.
func readDDTestDataSource(t *testing.T, status int) *datasource.ReadResponse {
	t.Helper()
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, req.Method, http.MethodGet)
		assert.Equal(t, req.URL.Path, "/api/v2/tests/25/")

		id, engagement, title := 25, 8, "SAST Scan"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusOK {
			_ = json.NewEncoder(w).Encode(dd.Test{
				Id:          &id,
				TestType:    1,
				Engagement:  &engagement,
				Title:       &title,
				TargetStart: time.Date(2026, 7, 28, 0, 0, 0, 0, time.UTC),
				TargetEnd:   time.Date(2031, 7, 28, 0, 0, 0, 0, time.UTC),
			})
		}
	}))
	t.Cleanup(srv.Close)

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	d := &ddTestDataSource{terraformDatasource: terraformDatasource{client: client, dataProvider: ddTestDataProvider{}}}

	schemaResp := &datasource.SchemaResponse{}
	d.Schema(ctx, datasource.SchemaRequest{}, schemaResp)
	assert.Equal(t, schemaResp.Diagnostics.HasError(), false)

	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
	config := state
	assert.Equal(t, config.Set(ctx, &ddTestResourceData{Id: types.StringValue("25"), Tags: types.SetNull(types.StringType)}).HasError(), false)

	resp := &datasource.ReadResponse{State: state}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config(config)}, resp)
	return resp
}

func TestDDTestDataSourceRead(t *testing.T) {
	resp := readDDTestDataSource(t, http.StatusOK)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Read: %v", resp.Diagnostics.Errors())
	}

	var out ddTestResourceData
	assert.Equal(t, resp.State.Get(context.Background(), &out).HasError(), false)
	assert.Equal(t, out.Id.ValueString(), "25")
	assert.Equal(t, out.Title.ValueString(), "SAST Scan")
	assert.Equal(t, out.Engagement.ValueInt64(), int64(8))
}

func TestDDTestDataSourceReadNotFound(t *testing.T) {
	resp := readDDTestDataSource(t, http.StatusNotFound)

	assert.Equal(t, resp.Diagnostics.ErrorsCount(), 1)
	assert.Equal(t, resp.Diagnostics.Errors()[0].Summary(), "Resource Not Found")
}

// newSystemSettingsResourceForTest returns the system_settings singleton wired to client, with null Plan and State.
func newSystemSettingsResourceForTest(t *testing.T, ctx context.Context, client *dd.ClientWithResponses) (*systemSettingsResource, tfsdk.Plan, tfsdk.State) {
	t.Helper()

	r := &systemSettingsResource{
		terraformResource: terraformResource{
			typeName:     "defectdojo_system_settings",
			dataProvider: systemSettingsDataProvider{},
			client:       client,
		},
	}

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	assert.Equal(t, schemaResp.Diagnostics.HasError(), false)

	nullRaw := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)

	return r,
		tfsdk.Plan{Schema: schemaResp.Schema, Raw: nullRaw},
		tfsdk.State{Schema: schemaResp.Schema, Raw: nullRaw}
}

// DefectDojo keeps exactly one system settings row and has no create endpoint.
func TestSystemSettingsResourceCreateAdoptsSingleton(t *testing.T) {
	ctx := context.Background()

	var (
		mu       sync.Mutex
		requests []string
		gotBody  dd.PatchedSystemSettingsRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		requests = append(requests, req.Method+" "+req.URL.Path)
		id := 1
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(dd.PaginatedSystemSettingsList{Count: 1, Results: []dd.SystemSettings{{Id: &id}}})
		case http.MethodPatch:
			if err := json.NewDecoder(req.Body).Decode(&gotBody); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(dd.SystemSettings{Id: &id, DeleteDuplicates: gotBody.DeleteDuplicates})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, plan, state := newSystemSettingsResourceForTest(t, ctx, client)
	assert.Equal(t, plan.Set(ctx, &systemSettingsResourceData{Id: types.StringUnknown(), DeleteDuplicates: types.BoolValue(true)}).HasError(), false)

	resp := &resource.CreateResponse{State: state}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Create: %v", resp.Diagnostics.Errors())
	}

	mu.Lock()
	defer mu.Unlock()

	assert.DeepEqual(t, requests, []string{"GET /api/v2/system_settings/", "PATCH /api/v2/system_settings/1/"})
	assert.Equal(t, *gotBody.DeleteDuplicates, true)

	var out systemSettingsResourceData
	assert.Equal(t, resp.State.Get(ctx, &out).HasError(), false)
	assert.Equal(t, out.Id.ValueString(), "1")
	assert.Equal(t, out.DeleteDuplicates.ValueBool(), true)
}

// DefectDojo has no delete endpoint for the system settings row.
func TestSystemSettingsResourceDeleteOnlyRemovesState(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	r, _, state := newSystemSettingsResourceForTest(t, ctx, client)
	assert.Equal(t, state.Set(ctx, &systemSettingsResourceData{Id: types.StringValue("1")}).HasError(), false)

	resp := &resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics from Delete: %v", resp.Diagnostics.Errors())
	}
	assert.Equal(t, resp.State.Raw.IsNull(), true)
}
