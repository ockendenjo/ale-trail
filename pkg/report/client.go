package report

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3Types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Client interface {
	GetReportFile(ctx context.Context, date string) (*FileWithETag, error)
	PutReportFile(ctx context.Context, date string, fileWithETag *FileWithETag) error
}

func NewClient(s3Client *s3.Client, bucketName string) Client {
	return &client{
		s3Client:   s3Client,
		bucketName: bucketName,
	}
}

type client struct {
	s3Client   *s3.Client
	bucketName string
}

func (c *client) GetReportFile(ctx context.Context, date string) (*FileWithETag, error) {
	key := date + ".json"

	res, err := c.s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &c.bucketName,
		Key:    &key,
	})
	if err != nil {
		if _, b := errors.AsType[*s3Types.NoSuchKey](err); b {
			return &FileWithETag{File: &File{Reports: make([]*Record, 0)}}, nil
		}
		return nil, err
	}

	defer func() {
		_ = res.Body.Close()
	}()

	var file *File
	err = json.NewDecoder(res.Body).Decode(&file)
	if err != nil {
		return nil, err
	}

	return &FileWithETag{
		File: file,
		ETag: res.ETag,
	}, nil
}

func (c *client) PutReportFile(ctx context.Context, date string, fileWithETag *FileWithETag) error {
	key := date + ".json"

	b, err := json.Marshal(fileWithETag.File)
	if err != nil {
		return err
	}

	_, err = c.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:  &c.bucketName,
		Key:     &key,
		IfMatch: fileWithETag.ETag,
		Body:    bytes.NewReader(b),
	})
	return err
}
