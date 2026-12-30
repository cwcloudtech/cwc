package client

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
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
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
	Project       int    `json:"project_id"`
	Region        string `json:"region"`
	Ip_address    string `json:"ip_address"`
	Project_name  string `json:"project_name"`
	Project_url   string `json:"project_url"`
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
}

// RegistryLogin is what docker login needs for a registry. ExpiresAt is empty when the
// password is permanent.
type RegistryLogin struct {
	Server    string `json:"server"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Image     string `json:"image"`
	ExpiresAt string `json:"expires_at"`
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

type AiAdaptersResponse struct {
	Status   string   `json:"status"`
	Adapters []string `json:"adapters"`
}

type AIAdapterHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AIAdapter struct {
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
}

type AIAdapterRequest struct {
	Name     string            `json:"name"`
	Url      string            `json:"url"`
	Username string            `json:"username"`
	Password string            `json:"password"`
	Headers  []AIAdapterHeader `json:"headers"`
	Timeout  int               `json:"timeout"`
	CheckTls bool              `json:"check_tls"`
	IsPublic bool              `json:"is_public"`
}

type AIAdapterResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Id      string `json:"id"`
}

type ExternalAIAdaptersResponse struct {
	Status   string      `json:"status"`
	Adapters []AIAdapter `json:"adapters"`
}

type Prompt struct {
	Adapter string `json:"adapter"`
	Message string `json:"message"`
	ListId  string `json:"list_id,omitempty"`
}

type PromptResponse struct {
	Status   string `json:"status"`
	Response string `json:"response"`
	ListId   string `json:"list_id"`
	// Prompt_id string `json:"prompt_id"`
}

type ApiKey struct {
	Accesskey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

type Project struct {
	Id        int        `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Url       string     `json:"url"`
	CreatedAt string     `json:"created_at"`
	Instances []Instance `json:"instances"`
}

type AddProjectBody struct {
	Name           string              `json:"name"`
	Host           string              `json:"host"`
	Token          string              `json:"token"`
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

type LanguagesResponse struct {
	Languages []string `json:"languages"`
}

type TriggerKindsResponse struct {
	TriggerKinds []string `json:"kinds"`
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

type AddFunctionBody struct {
	Is_public bool            `json:"is_public"`
	Content   FunctionContent `json:"content"`
}

type UpdateFunctionBody struct {
	Id        string          `json:"id"`
	Is_public bool            `json:"is_public"`
	Content   FunctionContent `json:"content"`
}

type FunctionCodeTemplate struct {
	Args     []string `json:"args"`
	Language string   `json:"language"`
}

type FunctionCodeTemplateResponse struct {
	Status   string `json:"status"`
	Code     int    `json:"code"`
	Template string `json:"template"`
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

type SyncronousInvocation struct {
	Status     string     `json:"status"`
	Code       int        `json:"code"`
	Invocation Invocation `json:"entity"`
}

type InvocationDisplay struct {
	Id          string `json:"id"`
	Invoker_id  int    `json:"invoker_id"`
	Function_id string `json:"function_id"`
	State       string `json:"state"`
	Created_at  string `json:"created_at"`
	Updated_at  string `json:"updated_at"`
	Result      string `json:"result"`
}

type InvocationsResponse struct {
	Status     string       `json:"status"`
	Code       int          `json:"code"`
	StartIndex int          `json:"start_index"`
	MaxIndex   int          `json:"max_index"`
	Results    []Invocation `json:"results"`
}

type InvocationAddContent struct {
	Args        []Argument `json:"args"`
	Function_id string     `json:"function_id"`
}

type AddInvocationBody struct {
	Content InvocationAddContent `json:"content"`
}

type InvocationUpdate struct {
	Id               string            `json:"id"`
	Invoker_id       int               `json:"invoker_id"`
	Content          InvocationContent `json:"content"`
	Invoker_username string            `json:"invoker_username"`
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

type AddTriggerBody struct {
	Kind    string         `json:"kind"`
	Content TriggerContent `json:"content"`
}

type ObjectTypeContent struct {
	Name             string   `json:"name"`
	Public           bool     `json:"public"`
	DecodingFunction string   `json:"decoding_function"`
	Triggers         []string `json:"triggers"`
}

type ObjectType struct {
	Id      string            `json:"id"`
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

type Data struct {
	Id        string `json:"id"`
	Device_id string `json:"device_id"`
	Content   string `json:"content"`
}

type Deployment struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Hash        string `json:"hash"`
	Cluster_id  int    `json:"cluster_id"`
	Project_id  int    `json:"project_id"`
	Env_id      int    `json:"env_id"`
	User_id     int    `json:"user_id"`
	Created_at  string `json:"created_at"`
	Namespace   string `json:"namespace"`
}
type DeploymentDisplay struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Created_at string `json:"created_at"`
}

type Pod struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Ip         string `json:"ip"`
	Start_time string `json:"start_time"`
}

type ContainerState struct {
	Running    bool `json:"running"`
	Terminated bool `json:"terminated"`
	Waiting    bool `json:"waiting"`
}

type Container struct {
	Id            string         `json:"id"`
	Name          string         `json:"name"`
	Image         string         `json:"image"`
	Started       string         `json:"started"`
	Restart_count string         `json:"restart_count"`
	State         ContainerState `json:"state"`
}

type DeploymentProject struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type DeploymentEnvironment struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type DeploymentByIdResponse struct {
	Name        string                `json:"name"`
	Namespace   string                `json:"namespace"`
	Pods        []Pod                 `json:"pods"`
	Containers  []Container           `json:"containers"`
	Project     DeploymentProject     `json:"project"`
	Environment DeploymentEnvironment `json:"environment"`
}

type CreationDeployment struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Cluster_id  int    `json:"cluster_id"`
	Project_id  int    `json:"project_id"`
	Env_id      int    `json:"env_id"`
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

type PromptList struct {
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
	UserId    int    `json:"user_id"`
	Id        string `json:"id"`
	CreatedAt string `json:"created_at"`
}

type PromptHistoryResponse struct {
	Status      string       `json:"status"`
	PromptLists []PromptList `json:"prompt_lists"`
	Cid         string       `json:"cid"`
	Total       int          `json:"total"`
	StartIndex  int          `json:"start_index"`
	MaxResults  int          `json:"max_results"`
}

type PromptUsage struct {
	Total      int `json:"total"`
	Prompt     int `json:"prompt"`
	Completion int `json:"completion"`
}

type PromptAnswer struct {
	Usage    PromptUsage `json:"usage"`
	Status   string      `json:"status"`
	Response string      `json:"response"`
}

type PromptSettings struct {
	TopP        *float64 `json:"top_p"`
	MaxTokens   int      `json:"max_tokens"`
	Temperature *float64 `json:"temperature"`
}

type PromptRequest struct {
	Adapter    string         `json:"adapter"`
	ListId     *string        `json:"list_id"`
	Message    string         `json:"message"`
	Messages   []interface{}  `json:"messages"`
	Settings   PromptSettings `json:"settings"`
	PromptId   *string        `json:"prompt_id"`
	Regenerate bool           `json:"regenerate"`
}

type PromptItem struct {
	Answer       PromptAnswer  `json:"answer"`
	Id           string        `json:"id"`
	PromptListId string        `json:"prompt_list_id"`
	UpdatedAt    string        `json:"updated_at"`
	Prompt       PromptRequest `json:"prompt"`
	UserId       int           `json:"user_id"`
	Adapter      string        `json:"adapter"`
	CreatedAt    string        `json:"created_at"`
}

type PromptDetailsResponse struct {
	Status     string       `json:"status"`
	PromptList PromptList   `json:"prompt_list"`
	Prompts    []PromptItem `json:"prompts"`
	Cid        string       `json:"cid"`
	HttpCode   int          `json:"http_code"`
}

type StorageKV struct {
	Key       string      `json:"key"`
	Payload   interface{} `json:"payload"`
	TTL       *int        `json:"ttl,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
	Source    string      `json:"source,omitempty"`
}

type StorageKVDisplay struct {
	Key       string `json:"key" header:"Key"`
	Payload   string `json:"payload" header:"Payload"`
	CreatedAt string `json:"created_at" header:"Created At"`
	UpdatedAt string `json:"updated_at" header:"Updated At"`
	Source    string `json:"source" header:"Source"`
}

type SimplifiedStorageKVResponse struct {
	Key       string      `json:"key"`
	Message   string      `json:"message,omitempty"`
	Payload   interface{} `json:"payload"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
	Source    string      `json:"source,omitempty"`
}

type StorageKVCreateRequest struct {
	Key     string      `json:"key"`
	Payload interface{} `json:"payload"`
	TTL     *int        `json:"ttl,omitempty"`
}

type StorageKVUpdateRequest struct {
	Payload interface{} `json:"payload"`
	TTL     *int        `json:"ttl,omitempty"`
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
}
