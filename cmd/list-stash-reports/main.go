package main

import (
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/ockendenjo/ale-trail/pkg/apighandler"
	"github.com/ockendenjo/ale-trail/pkg/report"
	"github.com/ockendenjo/handler"
)

func main() {
	handler.BuildAndStart(func(awsConfig aws.Config) apighandler.H {
		bucketName := handler.MustGetEnv("DATA_BUCKET")
		s3Client := s3.NewFromConfig(awsConfig)

		h := &lambdaHandler{
			reportClient: report.NewClient(s3Client, bucketName),
		}
		return apighandler.GetHandler(h.handle, http.StatusNoContent)
	})
}

type lambdaHandler struct {
	reportClient report.Client
}

func (h *lambdaHandler) handle(ctx *handler.Context, event events.APIGatewayProxyRequest) (*report.File, error) {
	date := event.PathParameters["date"]
	if date == "" {
		return nil, apighandler.HttpError{StatusCode: http.StatusBadRequest, Message: "missing date"}
	}

	fileWithETag, err := h.reportClient.GetReportFile(ctx, date)
	if err != nil {
		return nil, err
	}

	return fileWithETag.File, nil
}
