package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConcurrentDebits(t *testing.T) {
	app := newApp()
	post := func(amount string) int {
		req := httptest.NewRequest("POST", "/transaction", strings.NewReader(`{"user_id":"user123","amount":`+amount+`}`))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req, -1)
		if err != nil {
			t.Error(err)
			return 0
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if post("0.001") != 400 {
		t.Fatal("accepted sub-cent credit")
	}
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- post("-7500") }()
	}
	first, second := <-results, <-results
	if !((first == 200 && second == 400) || (second == 200 && first == 400)) || post("-2500") != 200 || post("-0.01") != 400 {
		t.Fatal("expected exactly one successful debit and 2500 remaining")
	}
}

func TestRetrySettlesOnlyOnce(t *testing.T) {
	app := newApp()
	type result struct {
		status   int
		replayed bool
	}
	submit := func(amount string) result {
		req := httptest.NewRequest("POST", "/transaction", strings.NewReader(`{"user_id":"user123","amount":`+amount+"}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "order-1")
		res, err := app.Test(req, -1)
		if err != nil {
			t.Error(err)
			return result{}
		}
		defer res.Body.Close()
		return result{res.StatusCode, res.Header.Get("Idempotency-Replayed") == "true"}
	}
	done := make(chan result, 2)
	for i := 0; i < 2; i++ {
		go func() { done <- submit("-500") }()
	}
	x, y := <-done, <-done
	if x.status != 200 || y.status != 200 || x.replayed == y.replayed {
		t.Fatalf("unexpected responses: %+v, %+v", x, y)
	}
	if submit("-501").status != 409 {
		t.Fatal("accepted changed order")
	}
	res, err := app.Test(httptest.NewRequest("GET", "/balance/user123", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var w Wallet
	if err := json.NewDecoder(res.Body).Decode(&w); err != nil || w.Balance != 9500 {
		t.Fatalf("balance: %v", w)
	}
}
