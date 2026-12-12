package oag

import (
	"context"
	"testing"

	"dintal.io/ontology/internal/memstore"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// TestGraphTraverse_MultiHop 模拟汽车零售场景:
// Dealer(浦东店) ← signed_at ← TestDrive(上月) → customer_of → Customer → assigned_to → SalesAdvisor
// 过滤: TestDrive 上月 + Customer 无订单
func TestGraphTraverse_MultiHop(t *testing.T) {
	store := memstore.NewRegistryStore()
	ctx := context.Background()

	// --- 种子数据 ---
	// 经销商
	_ = store.Put(ctx, &registry.Entity{ID: "dealer:pudong", EntityType: "Dealer", TenantID: "t1", Props: map[string]any{"name": "上海浦东店"}})
	_ = store.Put(ctx, &registry.Entity{ID: "dealer:wangjing", EntityType: "Dealer", TenantID: "t1", Props: map[string]any{"name": "望京店"}})

	// 试驾记录 (浦东店)
	_ = store.Put(ctx, &registry.Entity{ID: "td:001", EntityType: "TestDrive", TenantID: "t1", Props: map[string]any{"test_date": "2026-05-15", "status": "completed"}})
	_ = store.Put(ctx, &registry.Entity{ID: "td:002", EntityType: "TestDrive", TenantID: "t1", Props: map[string]any{"test_date": "2026-05-20", "status": "completed"}})
	_ = store.Put(ctx, &registry.Entity{ID: "td:003", EntityType: "TestDrive", TenantID: "t1", Props: map[string]any{"test_date": "2026-04-10", "status": "completed"}}) // 4月的，应被过滤

	// 客户
	_ = store.Put(ctx, &registry.Entity{ID: "cust:zhang", EntityType: "Customer", TenantID: "t1", Props: map[string]any{"name": "张三"}})
	_ = store.Put(ctx, &registry.Entity{ID: "cust:li", EntityType: "Customer", TenantID: "t1", Props: map[string]any{"name": "李四"}})
	_ = store.Put(ctx, &registry.Entity{ID: "cust:wang", EntityType: "Customer", TenantID: "t1", Props: map[string]any{"name": "王五"}})

	// 销售顾问
	_ = store.Put(ctx, &registry.Entity{ID: "adv:a1", EntityType: "SalesAdvisor", TenantID: "t1", Props: map[string]any{"name": "顾问A"}})
	_ = store.Put(ctx, &registry.Entity{ID: "adv:a2", EntityType: "SalesAdvisor", TenantID: "t1", Props: map[string]any{"name": "顾问B"}})

	// 订单 (只有张三下了单)
	_ = store.Put(ctx, &registry.Entity{ID: "order:001", EntityType: "SalesOrder", TenantID: "t1", Props: map[string]any{"amount": 250000}})

	// --- 关系 ---
	// TestDrive → signed_at → Dealer
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r1", TenantID: "t1", RelationType: "signed_at", FromEntityID: "td:001", ToEntityID: "dealer:pudong", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r2", TenantID: "t1", RelationType: "signed_at", FromEntityID: "td:002", ToEntityID: "dealer:pudong", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r3", TenantID: "t1", RelationType: "signed_at", FromEntityID: "td:003", ToEntityID: "dealer:pudong", LifecycleState: registry.LifecycleActive})

	// TestDrive → customer_of → Customer
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r4", TenantID: "t1", RelationType: "customer_of", FromEntityID: "td:001", ToEntityID: "cust:zhang", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r5", TenantID: "t1", RelationType: "customer_of", FromEntityID: "td:002", ToEntityID: "cust:li", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r6", TenantID: "t1", RelationType: "customer_of", FromEntityID: "td:003", ToEntityID: "cust:wang", LifecycleState: registry.LifecycleActive})

	// Customer → assigned_to → SalesAdvisor
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r7", TenantID: "t1", RelationType: "assigned_to", FromEntityID: "cust:zhang", ToEntityID: "adv:a1", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r8", TenantID: "t1", RelationType: "assigned_to", FromEntityID: "cust:li", ToEntityID: "adv:a1", LifecycleState: registry.LifecycleActive})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r9", TenantID: "t1", RelationType: "assigned_to", FromEntityID: "cust:wang", ToEntityID: "adv:a2", LifecycleState: registry.LifecycleActive})

	// Customer → places → SalesOrder (只有张三下了单)
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r10", TenantID: "t1", RelationType: "places", FromEntityID: "cust:zhang", ToEntityID: "order:001", LifecycleState: registry.LifecycleActive})

	// --- 构建 OAG Service ---
	svc := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{
		"Dealer":       {},
		"TestDrive":    {},
		"Customer":     {},
		"SalesAdvisor": {},
		"SalesOrder":   {},
	}}, store, store)

	// --- 测试: 从浦东店出发，找上月试驾但未下单的客户 ---
	plan := TraversalPlan{
		Seeds: []TraversalSeed{{EntityType: "Dealer", Filters: map[string]any{"name": "上海浦东店"}}},
		Steps: []TraversalStep{
			{StepID: "test_drives", Direction: "in", RelationType: "signed_at", TargetType: "TestDrive", Filters: map[string]any{
				"test_date": map[string]any{"$gte": "2026-05-01", "$lt": "2026-06-01"},
			}},
			{StepID: "customers", Direction: "out", RelationType: "customer_of", TargetType: "Customer"},
			{StepID: "no_order", Direction: "out", RelationType: "places", TargetType: "SalesOrder",
				Existence: &ExistenceCheck{RelationType: "places", Direction: "out", TargetType: "SalesOrder", Negate: true}},
			{StepID: "advisors", Direction: "out", RelationType: "assigned_to", TargetType: "SalesAdvisor"},
		},
	}

	result, err := svc.Query(ctx, QueryRequest{
		QueryType:   QueryGraphTraverse,
		Traversal:   &plan,
		Constraints: Constraints{TenantID: "t1", Limit: 100},
	})
	if err != nil {
		t.Fatalf("graph traverse failed: %v", err)
	}
	if result.Traversal == nil {
		t.Fatal("expected traversal result, got nil")
	}

	// 验证步骤统计
	stats := result.Traversal.StepStats
	t.Logf("step stats: %+v", stats)

	// test_drives step: 从浦东店反向找 signed_at → 应得到 td:001, td:002 (td:003 是4月被过滤)
	if len(stats) < 1 || stats[0].StepID != "test_drives" {
		t.Fatalf("expected first step test_drives, got %+v", stats)
	}
	if stats[0].OutputSize != 2 {
		t.Errorf("expected 2 test drives (May only), got %d", stats[0].OutputSize)
	}

	// customers step: td:001→张三, td:002→李四 = 2 customers
	if len(stats) < 2 || stats[1].StepID != "customers" {
		t.Fatalf("expected second step customers, got %+v", stats)
	}
	if stats[1].OutputSize != 2 {
		t.Errorf("expected 2 customers, got %d", stats[1].OutputSize)
	}

	// no_order step: 张三有订单被过滤，李四无订单保留 → 1 customer
	if len(stats) < 3 || stats[2].StepID != "no_order" {
		t.Fatalf("expected third step no_order, got %+v", stats)
	}
	if stats[2].OutputSize != 1 {
		t.Errorf("expected 1 customer without order (李四), got %d", stats[2].OutputSize)
	}

	// advisors step: 李四 → assigned_to → 顾问A = 1 advisor
	if len(stats) < 4 || stats[3].StepID != "advisors" {
		t.Fatalf("expected fourth step advisors, got %+v", stats)
	}
	if stats[3].OutputSize != 1 {
		t.Errorf("expected 1 advisor, got %d", stats[3].OutputSize)
	}

	// 最终路径应包含顾问A
	if len(result.Traversal.Paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(result.Traversal.Paths))
	}
	if result.Traversal.Paths[0].Nodes[0].EntityID != "adv:a1" {
		t.Errorf("expected advisor adv:a1, got %s", result.Traversal.Paths[0].Nodes[0].EntityID)
	}
}

func TestGraphTraverse_ExistenceCheckNonNegated(t *testing.T) {
	store := memstore.NewRegistryStore()
	ctx := context.Background()

	_ = store.Put(ctx, &registry.Entity{ID: "c1", EntityType: "Customer", TenantID: "t1", Props: map[string]any{"name": "A"}})
	_ = store.Put(ctx, &registry.Entity{ID: "c2", EntityType: "Customer", TenantID: "t1", Props: map[string]any{"name": "B"}})
	_ = store.Put(ctx, &registry.Entity{ID: "o1", EntityType: "Order", TenantID: "t1", Props: map[string]any{}})
	_ = store.PutRelation(ctx, &registry.RelationInstance{ID: "r1", TenantID: "t1", RelationType: "places", FromEntityID: "c1", ToEntityID: "o1", LifecycleState: registry.LifecycleActive})

	svc := NewService(&schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Customer": {}, "Order": {}}}, store, store)

	// 找有订单的客户
	plan := TraversalPlan{
		Seeds: []TraversalSeed{{EntityType: "Customer"}},
		Steps: []TraversalStep{
			{StepID: "has_order", Existence: &ExistenceCheck{RelationType: "places", Direction: "out", TargetType: "Order", Negate: false}},
		},
	}

	result, err := svc.Query(ctx, QueryRequest{QueryType: QueryGraphTraverse, Traversal: &plan, Constraints: Constraints{TenantID: "t1"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Traversal.StepStats[0].OutputSize != 1 {
		t.Errorf("expected 1 customer with order, got %d", result.Traversal.StepStats[0].OutputSize)
	}
}

func TestGraphTraverse_EmptySeeds(t *testing.T) {
	store := memstore.NewRegistryStore()
	svc := NewService(&schema.OntologyModel{}, store, store)

	plan := TraversalPlan{
		Seeds: []TraversalSeed{{EntityType: "Unknown"}},
		Steps: []TraversalStep{{StepID: "s1", Direction: "out", RelationType: "x", TargetType: "Y"}},
	}
	result, err := svc.Query(context.Background(), QueryRequest{QueryType: QueryGraphTraverse, Traversal: &plan, Constraints: Constraints{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Traversal.Paths) != 0 {
		t.Errorf("expected 0 paths for empty seeds, got %d", len(result.Traversal.Paths))
	}
}
