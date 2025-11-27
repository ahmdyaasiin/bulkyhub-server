package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/common"
)

func (u *Usecase) CreateFile(ctx context.Context, req dto.CreateFileRequest) (*dto.CreateFileResponse, error) {
	key := fmt.Sprintf("public/%d/%s-%s%s", time.Now().Year(), common.ToSlug(common.GetFilenameWithoutExtension(req.Filename)), common.GenerateRandomStringLower(10), common.GetFileExtension(req.Filename))

	presign, err := u.s3.PUTPresignURL(ctx, key, req.ContentType, req.Size)
	if err != nil {

		return nil, err
	}

	return &dto.CreateFileResponse{
		PresignURL: presign.URL,
		Key:        key,
		PublicURL:  u.s3.GetPublicURL(key),
		ExpiresIn:  600,
	}, nil
}
