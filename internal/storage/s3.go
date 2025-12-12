package storage

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"media-service/internal/config"
)

// UploadOptions contains metadata and tags for file upload
type UploadOptions struct {
	Metadata map[string]string
	Tags     map[string]string
}

type Storage interface {
	Upload(reader io.Reader, filename string, opts *UploadOptions) (string, error)
	Download(key string) ([]byte, error)
	Delete(key string) error
	DeletePrefix(prefix string) error
	ListObjects(prefix string) ([]string, error)
}

type S3Storage struct {
	client *s3.Client
	bucket string
}

func NewS3Storage(cfg *config.Config) (*S3Storage, error) {
	if cfg.AWSBucket == "" {
		return nil, fmt.Errorf("AWS_BUCKET não configurado")
	}

	ctx := context.Background()

	// Configurar HTTP client com TLS inseguro se necessário
	var httpClient *http.Client
	if cfg.AWSTLSInsecure {
		transport := &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		}
		httpClient = &http.Client{
			Transport: transport,
		}
	}

	// Carregar configuração AWS
	configOptions := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.AWSRegion),
	}
	if httpClient != nil {
		configOptions = append(configOptions, awsconfig.WithHTTPClient(httpClient))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, configOptions...)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configuração AWS: %w", err)
	}

	// Se credenciais explícitas foram fornecidas, use-as
	if cfg.AWSAccessKey != "" && cfg.AWSSecretKey != "" {
		awsCfg.Credentials = credentials.NewStaticCredentialsProvider(
			cfg.AWSAccessKey,
			cfg.AWSSecretKey,
			"",
		)
	}

	// Configurar opções do cliente S3
	clientOptions := []func(*s3.Options){}

	// Se endpoint customizado foi fornecido, use-o (para MinIO, DigitalOcean Spaces, etc.)
	if cfg.AWSEndpoint != "" {
		clientOptions = append(clientOptions, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.AWSEndpoint)
			o.UsePathStyle = true // Necessário para MinIO e alguns providers S3-compatíveis
		})
	}

	client := s3.NewFromConfig(awsCfg, clientOptions...)

	return &S3Storage{
		client: client,
		bucket: cfg.AWSBucket,
	}, nil
}

func (s *S3Storage) Upload(reader io.Reader, filename string, opts *UploadOptions) (string, error) {
	ctx := context.Background()

	input := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(filename),
		Body:   reader,
	}

	// Adicionar metadados customizados se fornecidos
	if opts != nil && opts.Metadata != nil && len(opts.Metadata) > 0 {
		input.Metadata = opts.Metadata
	}

	// Fazer upload do arquivo primeiro
	_, err := s.client.PutObject(ctx, input)
	if err != nil {
		return "", fmt.Errorf("erro ao fazer upload para S3: %w", err)
	}

	// Adicionar tags após o upload (se fornecidas)
	if opts != nil && opts.Tags != nil && len(opts.Tags) > 0 {
		var tagSet []types.Tag
		for key, value := range opts.Tags {
			tagSet = append(tagSet, types.Tag{
				Key:   aws.String(key),
				Value: aws.String(value),
			})
		}

		_, err = s.client.PutObjectTagging(ctx, &s3.PutObjectTaggingInput{
			Bucket:  aws.String(s.bucket),
			Key:     aws.String(filename),
			Tagging: &types.Tagging{TagSet: tagSet},
		})
		if err != nil {
			// Log warning mas não falha o upload
			// Tags são opcionais e podem falhar em alguns providers
			return filename, nil
		}
	}

	return filename, nil
}

func (s *S3Storage) Download(key string) ([]byte, error) {
	ctx := context.Background()

	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer download do S3: %w", err)
	}
	defer result.Body.Close()

	data, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler dados do S3: %w", err)
	}

	return data, nil
}

func (s *S3Storage) Delete(key string) error {
	ctx := context.Background()

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("erro ao deletar do S3: %w", err)
	}

	return nil
}

// ListObjects lista todos os objetos com o prefixo especificado
func (s *S3Storage) ListObjects(prefix string) ([]string, error) {
	ctx := context.Background()
	var keys []string

	paginator := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("erro ao listar objetos do S3: %w", err)
		}

		for _, obj := range output.Contents {
			if obj.Key != nil {
				keys = append(keys, *obj.Key)
			}
		}
	}

	return keys, nil
}

// DeletePrefix deleta todos os objetos com o prefixo especificado
func (s *S3Storage) DeletePrefix(prefix string) error {
	ctx := context.Background()

	// Listar todos os objetos com o prefixo
	keys, err := s.ListObjects(prefix)
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		return nil // Nenhum objeto para deletar
	}

	// Deletar em lotes (máximo de 1000 objetos por vez)
	const batchSize = 1000
	for i := 0; i < len(keys); i += batchSize {
		end := i + batchSize
		if end > len(keys) {
			end = len(keys)
		}

		batch := keys[i:end]
		var objects []types.ObjectIdentifier
		for _, key := range batch {
			objects = append(objects, types.ObjectIdentifier{
				Key: aws.String(key),
			})
		}

		_, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(s.bucket),
			Delete: &types.Delete{
				Objects: objects,
				Quiet:   aws.Bool(true),
			},
		})
		if err != nil {
			return fmt.Errorf("erro ao deletar objetos do S3: %w", err)
		}
	}

	return nil
}
