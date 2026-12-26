package admin

import (
	"cwc/utils"
	"net/http"
)

type UpdateInstanceRequest struct {
	Status string `json:"status"`
}

type LoginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ReponseLogin struct {
	Token     string `json:"token"`
	Confirmed bool   `json:"confirmed"`
}

type Client struct {
	region     string
	provider   string
	httpClient *http.Client
}

type Environment struct {
	Id                  int    `json:"id"`
	Name                string `json:"name"`
	Path                string `json:"path"`
	Roles               string `json:"roles"`
	IsPrivate           bool   `json:"is_private"`
	Description         string `json:"description"`
	EnvironmentTemplate string `json:"environment_template"`
	DocTemplate         string `json:"doc_template"`
	SubDomains          string `json:"subdomains"`
	LogUrl              string `json:"logo_url"`
}

type ResponseUsers struct {
	Result []User `json:"result"`
}

type ResponseUser struct {
	Result User `json:"result"`
}

type User struct {
	Id                 int    `json:"id"`
	Email              string `json:"email"`
	RegistrationNumber string `json:"registration_number"`
	Address            string `json:"address"`
	CompanyName        string `json:"company_name"`
	ContactInfo        string `json:"contact_info"`
	IsAdmin            bool   `json:"is_admin"`
	Confirmed          bool   `json:"confirmed"`
}

type AddEnvironmentType struct {
	Name                string `json:"name"`
	Path                string `json:"path"`
	Roles               string `json:"roles"`
	IsPrivate           bool   `json:"is_private"`
	Description         string `json:"description"`
	EnvironmentTemplate string `json:"environment_template"`
	DocTemplate         string `json:"doc_template"`
	SubDomains          string `json:"subdomains"`
	LogoUrl             string `json:"logo_url"`
}

type AttachInstanceRequest struct {
	ProjectId     int    `json:"project_id"`
	Name          string `json:"name"`
	Instance_type string `json:"type"`
}

type Dns_zones struct {
	Zones []string `json:"zones"`
}

type InstancesTypes struct {
	Types []string `json:"types"`
}
type Instance struct {
	Id            int    `json:"id"`
	Name          string `json:"name"`
	Zone          string `json:"zone"`
	Root_dns_zone string `json:"root_dns_zone"`
	Instance_type string `json:"type"`
	Environment   string `json:"environment"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	Email         string `json:"email"`
	Project       int    `json:"project_id"`
	Region        string `json:"region"`
	Ip_address    string `json:"ip_address"`
	Project_name  string `json:"project_name"`
	Project_url   string `json:"project_url"`
}

type Email struct {
	From      *string `json:"from,omitempty"`
	To        string  `json:"to"`
	Bcc       *string `json:"bcc,omitempty"`
	Subject   string  `json:"subject"`
	Content   string  `json:"content"`
	Templated bool    `json:"templated"`
}

type EmailResponse struct {
	Status string `json:"status"`
}

type Bucket struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	AccessKey string `json:"access_key"`
	Endpoint  string `json:"endpoint"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	Email     string `json:"email"`
	Type      string `json:"type"`
}

type Registry struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	AccessKey string `json:"access_key"`
	Endpoint  string `json:"endpoint"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	Type      string `json:"type"`
	Email     string `json:"email"`
}

type RenewCredentials struct {
	Email       string `json:"email"`
	UpdateCreds bool   `json:"update_creds"`
}

type ApiKey struct {
	Accesskey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

type Project struct {
	Id        int        `json:"id"`
	Name      string     `json:"name"`
	Url       string     `json:"url"`
	Type      string     `json:"type"`
	CreatedAt string     `json:"created_at"`
	Instances []Instance `json:"instances"`
}

type AddProjectBody struct {
	Name           string              `json:"name"`
	Host           string              `json:"host"`
	Token          string              `json:"token"`
	Email          string              `json:"email"`
	Namespace      string              `json:"namespace"`
	GitUsername    string              `json:"git_username"`
	Type           string              `json:"type,omitempty"`
	RepositoryType string              `json:"repository_type,omitempty"`
	ScionStorage   *utils.ScionStorage `json:"scion_storage,omitempty"`
}
type ProviderRegion struct {
	Name  string   `json:"name"`
	Zones []string `json:"zones"`
}
type ProviderRegions struct {
	Regions []ProviderRegion `json:"regions"`
}
type Provider struct {
	Name string `json:"name"`
}
type AvailableProviders struct {
	Providers []Provider `json:"providers"`
}

type CallbacksContent struct {
	Type         string `json:"type"`
	Endpoint     string `json:"endpoint"`
	Token        string `json:"token"`
	Client_id    string `json:"client_id"`
	User_data    string `json:"user_data"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Port         string `json:"port"`
	Subscription string `json:"subscription"`
	Qos          string `json:"qos"`
	Topic        string `json:"topic"`
}

type FunctionContent struct {
	Code      string             `json:"code"`
	Language  string             `json:"language"`
	Name      string             `json:"name"`
	Args      []string           `json:"args"`
	Regexp    string             `json:"regexp"`
	Callbacks []CallbacksContent `json:"callbacks"`
	Env       map[string]string  `json:"env"`
}

type Function struct {
	Id         string          `json:"id"`
	Owner_id   int             `json:"owner_id"`
	Content    FunctionContent `json:"content"`
	Is_public  bool            `json:"is_public"`
	Created_at string          `json:"created_at"`
	Updated_at string          `json:"updated_at"`
}

type FunctionDisplay struct {
	Id         string `json:"id"`
	Owner_id   int    `json:"owner_id"`
	Is_public  bool   `json:"is_public"`
	Name       string `json:"name"`
	Language   string `json:"language"`
	Created_at string `json:"created_at"`
	Updated_at string `json:"updated_at"`
}

type FunctionsResponse struct {
	Status     string     `json:"status"`
	Code       int        `json:"code"`
	StartIndex int        `json:"start_index"`
	MaxIndex   int        `json:"max_index"`
	Results    []Function `json:"results"`
}

type Argument struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type InvocationContent struct {
	Args        []Argument `json:"args"`
	State       string     `json:"state"`
	Result      string     `json:"result"`
	User_id     string     `json:"user_id"`
	Function_id string     `json:"function_id"`
}

type Invocation struct {
	Id         string            `json:"id"`
	Invoker_id int               `json:"invoker_id"`
	Updated_at string            `json:"updated_at"`
	Content    InvocationContent `json:"content"`
	Created_at string            `json:"created_at"`
}

type InvocationDisplay struct {
	Id          string `json:"id"`
	Invoker_id  int    `json:"invoker_id"`
	Function_id string `json:"function_id"`
	State       string `json:"state"`
	Created_at  string `json:"created_at"`
	Updated_at  string `json:"updated_at"`
}

type InvocationsResponse struct {
	Status     string       `json:"status"`
	Code       int          `json:"code"`
	StartIndex int          `json:"start_index"`
	MaxIndex   int          `json:"max_index"`
	Results    []Invocation `json:"results"`
}

type TriggerContent struct {
	Args        []Argument `json:"args"`
	Name        string     `json:"name"`
	Cron_expr   string     `json:"cron_expr"`
	Function_id string     `json:"function_id"`
}

type Trigger struct {
	Id         string         `json:"id"`
	Kind       string         `json:"kind"`
	Owner_id   int            `json:"owner_id"`
	Content    TriggerContent `json:"content"`
	Created_at string         `json:"created_at"`
	Updated_at string         `json:"updated_at"`
}

type TriggerDisplay struct {
	Id          string `json:"id"`
	Kind        string `json:"kind"`
	Owner_id    int    `json:"owner_id"`
	Name        string `json:"name"`
	Cron_expr   string `json:"cron_expr"`
	Function_id string `json:"function_id"`
	Created_at  string `json:"created_at"`
	Updated_at  string `json:"updated_at"`
}

type TriggersResponse struct {
	Status     string    `json:"status"`
	Code       int       `json:"code"`
	StartIndex int       `json:"start_index"`
	MaxIndex   int       `json:"max_index"`
	Results    []Trigger `json:"results"`
}

type FunctionOwner struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type InvocationInvoker struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type TriggerOwner struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type StorageKV struct {
	Key       string      `json:"key"`
	Payload   interface{} `json:"payload"`
	TTL       *int        `json:"ttl,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
	Source    string      `json:"source,omitempty"`
	UserId    int         `json:"user_id,omitempty"`
}

type StorageKVListResponse struct {
	Status     string      `json:"status"`
	Items      []StorageKV `json:"items"`
	Count      int         `json:"count"`
	TotalCount int         `json:"total_count"`
	StartIndex int         `json:"start_index"`
	MaxResults int         `json:"max_results"`
}

type StorageKVResponse struct {
	Status    string      `json:"status"`
	Key       string      `json:"key,omitempty"`
	Message   string      `json:"message,omitempty"`
	Payload   interface{} `json:"payload,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
	Source    string      `json:"source,omitempty"`
	Error     string      `json:"error,omitempty"`
	I18nCode  string      `json:"i18n_code,omitempty"`
	UserId    int         `json:"user_id,omitempty"`
}

type ObjectTypeContent struct {
	Name             string   `json:"name"`
	Public           bool     `json:"public"`
	DecodingFunction string   `json:"decoding_function"`
	Triggers         []string `json:"triggers"`
}

type ObjectType struct {
	Id      string            `json:"id"`
	User_id int               `json:"user_id"`
	Content ObjectTypeContent `json:"content"`
}

type ObjectTypesDisplay struct {
	Id               string `json:"id"`
	Name             string `json:"name"`
	Public           bool   `json:"public"`
	DecodingFunction string `json:"decoding_function"`
}

type UpdateObjectTypeBody struct {
	Content ObjectTypeContent `json:"content"`
}

type Device struct {
	Id            string `json:"id"`
	Username      string `json:"username"`
	Typeobject_id string `json:"typeobject_id"`
	Active        bool   `json:"active"`
}

type DeviceDisplay struct {
	Id            string `json:"id"`
	Username      string `json:"username"`
	Typeobject_id string `json:"typeobject_id"`
	Active        bool   `json:"active"`
}

type StringData struct {
	Id         string `json:"id"`
	Data_id    string `json:"data_id"`
	Device_id  string `json:"device_id"`
	Value      string `json:"value"`
	Created_at string `json:"created_at"`
}

type NumericData struct {
	Id         string  `json:"id"`
	Data_id    string  `json:"data_id"`
	Device_id  string  `json:"device_id"`
	Value      float64 `json:"value"`
	Created_at string  `json:"created_at"`
}

type Cluster struct {
	Id               int    `json:"id"`
	KubeconfigFileId int    `json:"kubeconfig_file_id"`
	Name             string `json:"name"`
	Platform         string `json:"platform"`
	Version          string `json:"version"`
	Created_at       string `json:"created_at"`
}

// DnsRecord is a record as its provider gives it. Ttl isn't always a number (an alias has
// none), and Data is a list for the providers which put all the values of a name in a
// single record: AWS, GCP and Azure.
type DnsRecord struct {
	Id     string      `json:"id"`
	Zone   string      `json:"zone"`
	Record string      `json:"record"`
	Ttl    interface{} `json:"ttl"`
	Type   string      `json:"type"`
	Data   interface{} `json:"data"`
}

type DnsRecordCreate struct {
	RecordName string `json:"record_name"`
	DnsZone    string `json:"dns_zone"`
	Type       string `json:"type"`
	Ttl        int    `json:"ttl"`
	Data       string `json:"data"`
}

type DnsRecordDelete struct {
	Id         string `json:"id"`
	RecordName string `json:"record_name"`
	DnsZone    string `json:"dns_zone"`
}

type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type DisplayMonitor struct {
	Id            string `json:"id"`
	Name          string `json:"name"`
	Family        string `json:"family"`
	Url           string `json:"url"`
	Method        string `json:"method"`
	Timeout       int    `json:"timeout"`
	Status        string `json:"status"`
	Response_time string `json:"response_time"`
	User_id       int    `json:"user_id"`
	Updated_at    string `json:"updated_at"`
}

type Monitor struct {
	Id                 string             `json:"id"`
	Type               string             `json:"type"`
	Name               string             `json:"name"`
	Family             string             `json:"family"`
	Url                string             `json:"url"`
	Method             string             `json:"method"`
	Expected_http_code string             `json:"expected_http_code"`
	Body               string             `json:"body"`
	Expected_contain   string             `json:"expected_contain"`
	Timeout            int                `json:"timeout"`
	Username           string             `json:"username"`
	Password           string             `json:"password"`
	Headers            []Header           `json:"headers"`
	Callbacks          []CallbacksContent `json:"callbacks"`
	Status             string             `json:"status"`
	Response_time      string             `json:"response_time"`
	User_id            int                `json:"user_id"`
	CheckTls           bool               `json:"check_tls"`
	Level              string             `json:"level"`
	Updated_at         string             `json:"updated_at"`
	Hash               string             `json:"hash"`
}

type DisplayContactForm struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	MailFrom   string `json:"mail_from"`
	MailTo     string `json:"mail_to"`
	UserId     int    `json:"user_id"`
	Updated_at string `json:"updated_at"`
}

type ContactForm struct {
	Id            string `json:"id"`
	Name          string `json:"name"`
	Hash          string `json:"hash"`
	UserId        int    `json:"user_id"`
	MailFrom      string `json:"mail_from"`
	MailTo        string `json:"mail_to"`
	CopyrightName string `json:"copyright_name"`
	LogoUrl       string `json:"logo_url"`
	TrustedIps    string `json:"trusted_ips"`
	CreatedAt     string `json:"created_at"`
	Updated_at    string `json:"updated_at"`
}

type AIAdapterHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AdminAIAdapter struct {
	Id        string            `json:"id"`
	Name      string            `json:"name"`
	UserId    int               `json:"user_id"`
	Url       string            `json:"url"`
	Username  string            `json:"username"`
	Password  string            `json:"password"`
	Headers   []AIAdapterHeader `json:"headers"`
	Timeout   int               `json:"timeout"`
	CheckTls  bool              `json:"check_tls"`
	IsPublic  bool              `json:"is_public"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
	Owner     AdapterOwner      `json:"owner"`
}

type AdapterOwner struct {
	Id    int    `json:"id"`
	Email string `json:"email"`
}

type AdminAIAdapterRequest struct {
	Name     string            `json:"name"`
	UserId   int               `json:"user_id"`
	Url      string            `json:"url"`
	Username string            `json:"username"`
	Password string            `json:"password"`
	Headers  []AIAdapterHeader `json:"headers"`
	Timeout  int               `json:"timeout"`
	CheckTls bool              `json:"check_tls"`
	IsPublic bool              `json:"is_public"`
}

type AdminAIAdapterResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Id      string `json:"id"`
}

type AdminAIAdaptersResponse struct {
	Status   string           `json:"status"`
	Adapters []AdminAIAdapter `json:"adapters"`
}

type AdminAIAdapterDetailResponse struct {
	Status  string         `json:"status"`
	Adapter AdminAIAdapter `json:"adapter"`
}
