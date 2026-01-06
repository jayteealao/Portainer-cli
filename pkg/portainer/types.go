package portainer

// Endpoint represents a Portainer environment/endpoint entry.
type Endpoint struct {
	ID          int    `json:"Id"`
	Name        string `json:"Name"`
	URL         string `json:"URL"`
	GroupID     int    `json:"GroupId"`
	Status      int    `json:"Status"`
	Type        int    `json:"Type"`
	PublicURL   string `json:"PublicURL"`
	TLS         bool   `json:"TLS"`
	EdgeKeySet  bool   `json:"EdgeKeySet"`
	Authorized  bool   `json:"Authorized"`
	Description string `json:"Description"`
}

// Stack represents a stack record returned by Portainer.
type Stack struct {
	ID           int    `json:"Id"`
	Name         string `json:"Name"`
	Type         int    `json:"Type"`
	Status       int    `json:"Status"`
	EndpointID   int    `json:"EndpointId"`
	CreationDate int64  `json:"CreationDate"`
	UpdateDate   int64  `json:"UpdateDate"`
	CreatedBy    string `json:"CreatedBy"`
	ProjectPath  string `json:"ProjectPath"`
}

// Container represents a Docker container as returned via the Portainer proxy.
type Container struct {
	ID      string   `json:"Id"`
	Names   []string `json:"Names"`
	Image   string   `json:"Image"`
	State   string   `json:"State"`
	Status  string   `json:"Status"`
	Created int64    `json:"Created"`
}
