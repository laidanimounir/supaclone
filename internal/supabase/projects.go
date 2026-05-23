package supabase

type Project struct {
	ID           string `json:"id"`
	Ref          string `json:"ref"`
	Name         string `json:"name"`
	Organization string `json:"organization_id"`
	Region       string `json:"region"`
	Status       string `json:"status"`
	Database     struct {
		Host         string `json:"host"`
		Version      string `json:"version"`
		MajorVersion int    `json:"major_version"`
	} `json:"database"`
}

func (p Project) IsHealthy() bool {
	return p.Status == "ACTIVE_HEALTHY"
}

func (p Project) IsActive() bool {
	return p.Status == "ACTIVE_HEALTHY" || p.Status == "ACTIVE_UNHEALTHY"
}

func (p Project) PoolerHost() string {
	region := p.Region
	if region == "" {
		region = "us-west-1"
	}
	return "aws-" + region + ".pooler.supabase.com"
}

func (p Project) PoolerUser() string {
	return "postgres." + p.Ref
}
