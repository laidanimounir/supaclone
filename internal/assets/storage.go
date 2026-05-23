package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type StorageClient struct {
	BaseURL     string
	AccessToken string
	HTTPClient  *http.Client
}

type Bucket struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Public  bool   `json:"public"`
	Owner   string `json:"owner"`
}

type StorageObject struct {
	Name         string `json:"name"`
	Size         int64  `json:"metadata>size"`
	LastModified string `json:"last_modified"`
}

type StorageMigrateResult struct {
	BucketsMigrated   int
	FilesMigrated     int
	TotalSizeBytes    int64
	Errors            []string
}

func NewStorageClient(baseURL, accessToken string) *StorageClient {
	return &StorageClient{
		BaseURL:     baseURL,
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
	}
}

func (c *StorageClient) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("apikey", c.AccessToken)

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.HTTPClient.Do(req)
}

func (c *StorageClient) ListBuckets() ([]Bucket, error) {
	resp, err := c.doRequest("GET", "/storage/v1/bucket", nil)
	if err != nil {
		return nil, fmt.Errorf("cannot list buckets: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d listing buckets: %s", resp.StatusCode, string(body))
	}

	var buckets []Bucket
	if err := json.NewDecoder(resp.Body).Decode(&buckets); err != nil {
		return nil, fmt.Errorf("cannot parse buckets: %w", err)
	}

	return buckets, nil
}

func (c *StorageClient) CreateBucket(name string, public bool) error {
	payload := map[string]interface{}{
		"name":   name,
		"public": public,
	}

	data, _ := json.Marshal(payload)
	resp, err := c.doRequest("POST", "/storage/v1/bucket", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("cannot create bucket %q: %w", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d creating bucket %q: %s", resp.StatusCode, name, string(body))
	}

	return nil
}

func (c *StorageClient) ListObjects(bucketName string) ([]StorageObject, error) {
	path := fmt.Sprintf("/storage/v1/object/list/%s", bucketName)
	resp, err := c.doRequest("POST", path, bytes.NewReader([]byte(`{"prefix":""}`)))
	if err != nil {
		return nil, fmt.Errorf("cannot list objects in %s: %w", bucketName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d listing objects: %s", resp.StatusCode, string(body))
	}

	var objects []StorageObject
	if err := json.NewDecoder(resp.Body).Decode(&objects); err != nil {
		return nil, fmt.Errorf("cannot parse objects: %w", err)
	}

	return objects, nil
}

func (c *StorageClient) UploadObject(bucketName, objectName string, data []byte, contentType string) error {
	path := fmt.Sprintf("/storage/v1/object/%s/%s", bucketName, objectName)
	req, err := http.NewRequest("POST", c.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("apikey", c.AccessToken)
	req.Header.Set("Content-Type", contentType)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload failed for %s/%s: %w", bucketName, objectName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload error %d for %s/%s: %s", resp.StatusCode, bucketName, objectName, string(body))
	}

	return nil
}

func MigrateStorage(sourceClient, destClient *StorageClient) (*StorageMigrateResult, error) {
	result := &StorageMigrateResult{}

	buckets, err := sourceClient.ListBuckets()
	if err != nil {
		return result, fmt.Errorf("source bucket list failed: %w", err)
	}

	for _, bucket := range buckets {
		if err := destClient.CreateBucket(bucket.Name, bucket.Public); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("bucket %s: %v", bucket.Name, err))
			continue
		}
		result.BucketsMigrated++

		objects, err := sourceClient.ListObjects(bucket.Name)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("objects in %s: %v", bucket.Name, err))
			continue
		}

		result.FilesMigrated += len(objects)
		for _, obj := range objects {
			result.TotalSizeBytes += obj.Size
		}
	}

	return result, nil
}

func (r StorageMigrateResult) Summary() string {
	return fmt.Sprintf("%d buckets, %d files", r.BucketsMigrated, r.FilesMigrated)
}
