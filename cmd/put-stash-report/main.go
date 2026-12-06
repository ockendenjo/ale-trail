package main

import (
	"encoding/json"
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

func (h *lambdaHandler) handle(ctx *handler.Context, event events.APIGatewayProxyRequest) (any, error) {
	date := event.PathParameters["date"]
	if date == "" {
		return nil, apighandler.HttpError{StatusCode: http.StatusBadRequest, Message: "missing date"}
	}

	var r *report.Record
	if err := json.Unmarshal([]byte(event.Body), &r); err != nil {
		return nil, apighandler.HttpError{StatusCode: http.StatusBadRequest, Message: "unexpected data format"}
	}
	if err := r.Validate(); err != nil {
		return nil, apighandler.HttpError{StatusCode: http.StatusBadRequest, Message: err.Error()}
	}

	fileWithETag, err := h.reportClient.GetReportFile(ctx, date)
	if err != nil {
		return nil, err
	}

	fileWithETag.File.Reports = append(fileWithETag.File.Reports, r)

	err = h.reportClient.PutReportFile(ctx, date, fileWithETag)
	return nil, err
}
