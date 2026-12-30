// Command gateway is the CloudFront dynamic and restricted content origin.
package main

import (
	"context"
	"github.com/YlanAllouche/perchkit/internal/gateway"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"log"
	"os"
)

func required(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatal("missing ", k)
	}
	return v
}
func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	g := gateway.New(cfg, required("TABLE_NAME"), required("BUCKET_NAME"))
	g.Secret = required("ORIGIN_SECRET")
	g.DisableAnalytics = os.Getenv("PERCHKIT_ANALYTICS") == "off"
	lambda.Start(g.Public)
}
