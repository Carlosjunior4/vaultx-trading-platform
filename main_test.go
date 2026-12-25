package main

import (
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
