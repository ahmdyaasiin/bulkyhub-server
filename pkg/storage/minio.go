package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucketName    string
	endpoint      string
	signatureHost string
	publicDomain  string
}

type IS3 interface {
	// Exists(ctx context.Context, key string) (bool, error)
	PUTPresignURL(ctx context.Context, key, contentType string, contentLength int64) (*v4.PresignedHTTPRequest, error)
	// GETPresignURL(ctx context.Context, key string) (*v4.PresignedHTTPRequest, error)
	// Copy(ctx context.Context, sourceKey, destinationKey string) error
	// Delete(ctx context.Context, key string) error
	GetPublicURL(key string) string
}

func New(endpoint, region, accessKey, secretKey, signatureHost, bucketName, publicDomain string) IS3 {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       region,
		Credentials: aws.NewCredentialsCache(
			credentials.NewStaticCredentialsProvider(
				accessKey,
				secretKey,
				"",
			),
		),
		EndpointResolver: s3.EndpointResolverFromURL(endpoint),
		UsePathStyle:     true,
	})

	return &S3{
		client: client,
		presignClient: s3.NewPresignClient(client, func(po *s3.PresignOptions) {
			po.ClientOptions = append(po.ClientOptions, func(o *s3.Options) {
				// set with different endpoint to avoid mismatch signature
				o.BaseEndpoint = aws.String(signatureHost)
				o.EndpointResolver = s3.EndpointResolverFromURL(signatureHost)
			})
		}),
		bucketName:    bucketName,
		endpoint:      endpoint,
		signatureHost: signatureHost,
		publicDomain:  publicDomain,
	}
}

func (storage *S3) PUTPresignURL(ctx context.Context, key, contentType string, contentLength int64) (*v4.PresignedHTTPRequest, error) {
	res, err := storage.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(storage.bucketName),
		Key:    aws.String(key),
		// ContentType:   aws.String(contentType),
		// ContentLength: aws.Int64(contentLength),
	}, s3.WithPresignExpires(10*time.Minute))
	if err != nil {

		return nil, err
	}

	res.URL = strings.Replace(res.URL, storage.signatureHost, storage.publicDomain, 1)
	return res, nil
}

func (storage *S3) GetPublicURL(key string) string {

	return fmt.Sprintf("%s/%s/%s", storage.publicDomain, storage.bucketName, key)
}
