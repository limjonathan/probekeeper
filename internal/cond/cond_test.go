package cond

import "testing"

func TestCompileEmptySet(t *testing.T) {
	s, err := Compile(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !s.Empty() {
		t.Fatal("empty set should report Empty()")
	}
	ok, err := s.Evaluate(Vars(200, 10, ""))
	if err != nil || !ok {
		t.Fatalf("empty set must pass, got ok=%v err=%v", ok, err)
	}
}

func TestStatusCondition(t *testing.T) {
	s, err := Compile([]string{"STATUS == 200"})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if ok, _ := s.Evaluate(Vars(200, 5, "")); !ok {
		t.Error("200 should pass STATUS == 200")
	}
	if ok, _ := s.Evaluate(Vars(503, 5, "")); ok {
		t.Error("503 should fail STATUS == 200")
	}
}

func TestResponseTimeCondition(t *testing.T) {
	s, err := Compile([]string{"RESPONSE_TIME < 500"})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if ok, _ := s.Evaluate(Vars(200, 499, "")); !ok {
		t.Error("499ms should pass")
	}
	if ok, _ := s.Evaluate(Vars(200, 500, "")); ok {
		t.Error("500ms should fail < 500")
	}
}

func TestBodyContainsCondition(t *testing.T) {
	s, err := Compile([]string{`BODY contains "healthy"`})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if ok, _ := s.Evaluate(Vars(200, 1, "all systems healthy")); !ok {
		t.Error("matching body should pass")
	}
	if ok, _ := s.Evaluate(Vars(200, 1, "down")); ok {
		t.Error("non-matching body should fail")
	}
}

func TestJSONPathCondition(t *testing.T) {
	s, err := Compile([]string{`JSON_PATH("$.healthy") == true`})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	body := `{"status":"up","healthy":true}`
	if ok, _ := s.Evaluate(Vars(200, 1, body)); !ok {
		t.Error("healthy:true should pass")
	}
	if ok, _ := s.Evaluate(Vars(200, 1, `{"healthy":false}`)); ok {
		t.Error("healthy:false should fail")
	}
}

func TestMultipleConditionsAllMustPass(t *testing.T) {
	s, err := Compile([]string{"STATUS == 200", "RESPONSE_TIME < 100"})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if ok, _ := s.Evaluate(Vars(200, 50, "")); !ok {
		t.Error("both passing should pass")
	}
	if ok, _ := s.Evaluate(Vars(200, 150, "")); ok {
		t.Error("second failing should fail overall")
	}
}

func TestCompileInvalidExpression(t *testing.T) {
	for _, bad := range []string{"STATUS ===", "notAVar == 1", "STATUS"} {
		if _, err := Compile([]string{bad}); err == nil {
			t.Errorf("%q should not compile", bad)
		}
	}
}

func TestCompileRejectsNonBoolResult(t *testing.T) {
	if _, err := Compile([]string{"len(BODY)"}); err == nil {
		t.Fatal("non-bool condition must be rejected at compile time")
	}
}

func TestEvaluateRuntimeError(t *testing.T) {
	s, err := Compile([]string{`JSON_PATH("$.missing") + 1 == 2`})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if _, err := s.Evaluate(Vars(200, 1, "short")); err == nil {
		t.Fatal("out-of-range index should produce runtime error")
	}
}
