package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

// func main() {
// 	line := "session_id=\"abc123\"; dnt=1; lang=en; lang=de"
// 	cookies, err := http.ParseCookie(line)
// 	if err != nil {
// 		panic(err)
// 	}
// 	for _, cookie := range cookies {
// 		fmt.Printf("%s: %s; Quoted: %t\n", cookie.Name, cookie.Value, cookie.Quoted)
// 	}

// }

func handler(w http.ResponseWriter, r *http.Request) {
	cookies := r.CookiesNamed("session")
	if len(cookies) > 0 {
		fmt.Fprintf(w, "session cookie = %s", cookies[0].Value)
	} else {
		fmt.Fprint(w, "session cookie not found")
	}
}

func main() {
	test := true
	size(test)
	// client
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: "abc123"})
	// client end

	w := httptest.NewRecorder()
	handler(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
