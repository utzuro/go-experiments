package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

func main() {
	// Load the CA certificate
	caCert, err := ioutil.ReadFile("cert.pem")
	if err != nil {
		log.Fatalf("failed to read CA certificate: %s", err)
	}

	// Create a CA certificate pool and add the CA certificate to it
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	// Create a TLS config with the CA certificate pool
	tlsConfig := &tls.Config{
		RootCAs: caCertPool,
	}

	// Create an HTTP client with the TLS config
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	// Make a request to the server
	resp, err := client.Get("https://localhost:8443")
	if err != nil {
		log.Fatalf("failed to make request: %s", err)
	}
	defer resp.Body.Close()

	// Print the response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("failed to read response body: %s", err)
	}
	fmt.Println(string(body))
}
