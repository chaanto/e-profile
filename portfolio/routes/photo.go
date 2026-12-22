package routes

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core"
	"github.com/chaanto/plaguin/sdk/core/respond"
)

// photoField is the multipart field an upload carries, the name plaguin's own uploads use.
const photoField = "file"

// jpegType is the one image type the page and both CVs are built to show.
const jpegType = "image/jpeg"

// notJPEG answers an upload without a JPEG in photoField.
var notJPEG = respond.InvalidInput.WithFields(map[string]string{photoField: "Choose a JPEG photo."})

// UploadPhoto serves POST /photo: Charlie, signed in, replaces the photo with a JPEG.
func UploadPhoto(svc *core.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		svc.Storage.RaiseBodyLimit(c)
		image, err := readJPEG(c)
		if err != nil {
			core.Respond(c, err, 0, nil)
			return
		}
		err = savePhoto(svc.DB.WithContext(c.Request.Context()), image, time.Now())
		core.Respond(c, err, http.StatusNoContent, nil)
	}
}

// ServePhoto serves GET /photo: the photo's bytes, or 404 while none was uploaded.
func ServePhoto(svc *core.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var photo resources.Photo
		if err := svc.DB.WithContext(c.Request.Context()).Take(&photo).Error; err != nil {
			core.Respond(c, err, 0, nil)
			return
		}
		c.Data(http.StatusOK, photo.ContentType, photo.Bytes)
	}
}

// readJPEG reads the uploaded file, judging its type by its bytes rather than by what the browser
// claims.
func readJPEG(c *gin.Context) ([]byte, error) {
	header, err := c.FormFile(photoField)
	if err != nil {
		return nil, notJPEG.Err(fmt.Sprintf("photo upload: %v", err))
	}
	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("photo upload: open %s: %w", header.Filename, err)
	}
	defer file.Close()
	image, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("photo upload: read %s: %w", header.Filename, err)
	}
	if http.DetectContentType(image) != jpegType {
		return nil, notJPEG.Err("photo upload: " + header.Filename + " is not a JPEG")
	}
	return image, nil
}

// savePhoto replaces the one photo row, or adds it when there is none.
func savePhoto(db *gorm.DB, image []byte, now time.Time) error {
	oneRow := clause.OnConflict{Columns: []clause.Column{{Name: "(true)", Raw: true}}, UpdateAll: true}
	return db.Clauses(oneRow).Create(&resources.Photo{Bytes: image, ContentType: jpegType, UpdatedAt: now}).Error
}
