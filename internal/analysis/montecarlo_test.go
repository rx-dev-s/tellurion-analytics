package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/rand"
	"slices"
	"sort"
	"testing"
)

func TestMonteCarloDeterministicPerSeed(t *testing.T) {
	resp := testResult("r1", 40)
	first, err := buildMonteCarloPayload(resp, 200, 42, MethodBootstrap)
	if err != nil {
		t.Fatalf("buildMonteCarloPayload: %v", err)
	}
	second, err := buildMonteCarloPayload(resp, 200, 42, MethodBootstrap)
	if err != nil {
		t.Fatalf("buildMonteCarloPayload: %v", err)
	}
	b1, _ := json.Marshal(first)
	b2, _ := json.Marshal(second)
	if !bytes.Equal(b1, b2) {
		t.Fatalf("same seed produced different results:\n%s\n%s", b1, b2)
	}

	other, err := buildMonteCarloPayload(resp, 200, 43, MethodBootstrap)
	if err != nil {
		t.Fatalf("buildMonteCarloPayload: %v", err)
	}
	b3, _ := json.Marshal(other)
	if bytes.Equal(b1, b3) {
		t.Fatalf("different seeds produced identical results")
	}
	if first.Seed != 42 || first.N != 200 || first.Method != MethodBootstrap {
		t.Fatalf("payload identity = %+v", first)
	}
	if first.P05 > first.P50 || first.P50 > first.P95 {
		t.Fatalf("percentiles out of order: %+v", first)
	}
}

// TestMonteCarloShuffleIsOrderSensitiveAndDeterministic（E3，2026-12-12）。
//
// 原用例比较 Mean/StdDev —— 二者对排列**不变**（shuffle 只换顺序，乘积累积
// 可交换），把 rng.Perm 换成「原样返回」也永远绿。这里改在重排向量层验证：
//   - 同一 rng 的前两次排列不同（真的在打乱）；
//   - 同一 seed 新建 rng 复现第一次排列（可复现）；
//   - 不同 seed 产生不同排列（seed 真的参与）；
//   - 排序后的多重集与输入一致（只换顺序，不增删样本）。
func TestMonteCarloShuffleIsOrderSensitiveAndDeterministic(t *testing.T) {
	returns := calculateReturns(testResult("r1", 40).PortfolioValues)
	if len(returns) < 8 {
		t.Fatalf("fixture returns 太少（%d），无法验证排列", len(returns))
	}

	rng := rand.New(rand.NewSource(7))
	first := shuffleDraw(returns, rng)
	second := shuffleDraw(returns, rng)
	if slices.Equal(first, second) {
		t.Fatal("同一 rng 连续两次 shuffle 得到相同排列：排列没有生效")
	}

	fresh := shuffleDraw(returns, rand.New(rand.NewSource(7)))
	if !slices.Equal(first, fresh) {
		t.Fatal("同一 seed 新建 rng 没有复现第一次排列：不可复现")
	}

	otherSeed := shuffleDraw(returns, rand.New(rand.NewSource(8)))
	if slices.Equal(first, otherSeed) {
		t.Fatal("不同 seed 得到相同排列：seed 没有参与 shuffle")
	}

	assertSameMultiset(t, returns, first)
	assertSameMultiset(t, returns, otherSeed)
}

// assertSameMultiset 断言两个切片是同一多重集（shuffle 只换顺序）。
func assertSameMultiset(t *testing.T, want, got []float64) {
	t.Helper()
	a := append([]float64(nil), want...)
	b := append([]float64(nil), got...)
	sort.Float64s(a)
	sort.Float64s(b)
	if !slices.Equal(a, b) {
		t.Fatalf("shuffle 改变了样本集合：\nwant %v\ngot  %v", a, b)
	}
}

func TestServiceMonteCarloSeedRules(t *testing.T) {
	reader := &fakeReader{results: map[string]*BacktestResponse{"r1": testResult("r1", 40)}}
	svc := newTestService(t, Options{Results: reader})

	if _, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 10}); !errors.Is(err, ErrSeedRequired) {
		t.Fatalf("missing seed: want ErrSeedRequired, got %v", err)
	}
	// seed=0 是合法的显式种子（F6），不是 time-based
	seed := int64(0)
	rep, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 10, Seed: &seed})
	if err != nil {
		t.Fatalf("seed=0: %v", err)
	}
	if rep.Status != ReportPending {
		t.Fatalf("POST must return pending, got %s", rep.Status)
	}
	// InlineExecutor：返回时计算已完成，可从 Store 读到 completed
	stored, err := svc.GetReport(t.Context(), rep.ReportID)
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}
	if stored.Status != ReportCompleted {
		t.Fatalf("stored status = %s", stored.Status)
	}
	var payload MonteCarloPayload
	if err := json.Unmarshal(stored.Body, &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload.Seed != 0 {
		t.Fatalf("stored seed = %d", payload.Seed)
	}

	if _, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 0, Seed: &seed}); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("n=0: want ErrInvalidParams, got %v", err)
	}
	if _, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: MaxMonteCarloN + 1, Seed: &seed}); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("n overflow: want ErrInvalidParams, got %v", err)
	}
	if _, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 10, Seed: &seed, Method: "jackknife"}); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("bad method: want ErrInvalidParams, got %v", err)
	}
}

func TestServiceMonteCarloReplayIsByteIdentical(t *testing.T) {
	store := NewMemory()
	reader := &fakeReader{results: map[string]*BacktestResponse{"r1": testResult("r1", 40)}}
	svc := newTestService(t, Options{Store: store, Results: reader})
	seed := int64(99)
	first, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 20, Seed: &seed})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := svc.MonteCarlo(t.Context(), MonteCarloRequest{RunID: "r1", N: 20, Seed: &seed})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if first.ReportID != second.ReportID {
		t.Fatalf("report_id drift: %s vs %s", first.ReportID, second.ReportID)
	}
	stored, err := svc.GetReport(t.Context(), first.ReportID)
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}
	if stored.Status != ReportCompleted {
		t.Fatalf("stored status = %s", stored.Status)
	}
	if !bytes.Equal(stored.Body, second.Body) {
		t.Fatalf("replay body differs from stored report body")
	}
	if rec, ok := store.mcRuns[first.ReportID]; !ok || rec.Seed != 99 {
		t.Fatalf("mc record = %+v, ok=%v", rec, ok)
	}
}
