package changelog_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	changelog "github.com/amomama/api-changelog"
)

func swagger(paths, definitions string) []byte {
	return []byte(fmt.Sprintf(`{"paths":%s,"definitions":%s}`, paths, definitions))
}

type renderCase struct {
	name string
	base []byte
	head []byte
	want string
}

var renderCases = []renderCase{
	{
		name: "endpoint added",
		base: swagger(`{}`, `{}`),
		head: swagger(`{"/pets":{"get":{"summary":"List pets","produces":["application/json"],
				"parameters":[{"name":"limit","in":"query","type":"integer","required":true}],
				"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		want: "### GET /pets · added\n\n**List pets**\n\nProduces `application/json`\n\n" +
			"**Parameters**\n\n- `limit` (query, integer, required)\n\n" +
			"**Response** `Pet`\n\n- `200` OK\n\n```json\n{\n  \"name\": \"string\"\n}\n```",
	},
	{
		name: "endpoint removed",
		base: swagger(`{"/pets":{"get":{"summary":"List pets","responses":{"200":{"description":"OK"}}}}}`, `{}`),
		head: swagger(`{}`, `{}`),
		want: "### GET /pets · removed\n\n**List pets**",
	},
	{
		name: "endpoint changed",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK"}}}}}`, `{}`),
		head: swagger(`{"/pets":{"get":{"deprecated":true,"produces":["application/json"],
				"responses":{"200":{"description":"OK"},"404":{"description":"Not found"}}}}}`, `{}`),
		want: "### GET /pets · changed\n\n- Deprecated\n- Produces changed from none to `application/json`\n" +
			"- Response `404` added",
	},
	{
		name: "no changes",
		base: swagger(`{"/pets":{"get":{"summary":"List","responses":{"200":{"description":"OK"}}}}}`, `{}`),
		head: swagger(`{"/pets":{"get":{"summary":"List","responses":{"200":{"description":"OK"}}}}}`, `{}`),
		want: "",
	},
	{
		name: "nested field added lists its children",
		base: swagger(`{"/pets":{"post":{"parameters":[{"name":"body","in":"body","schema":{"$ref":"#/definitions/Pet"}}],
				"responses":{}}}}`, `{"Pet":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		head: swagger(`{"/pets":{"post":{"parameters":[{"name":"body","in":"body","schema":{"$ref":"#/definitions/Pet"}}],
				"responses":{}}}}`, `{"Pet":{"type":"object","properties":{"name":{"type":"string"},
				"owner":{"type":"object","properties":{"id":{"type":"integer"}}}}}}`),
		want: "### POST /pets · changed\n\n- Request body: field `owner` added (object)\n  - `id` (integer)",
	},
	{
		name: "array field added lists nested children by depth",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"},"owners":{"type":"array","items":
				{"type":"object","properties":{"pet":{"type":"object","properties":{"name":{"type":"string"}}}}}}}}}`),
		want: "### GET /pets · changed\n\n- Response `200`: field `owners` added (array&lt;object&gt;)\n" +
			"  - `pet` (object)\n    - `name` (string)",
	},
	{
		name: "added array of refs is escaped and lists its fields",
		base: swagger(`{"/settings":{"put":{"parameters":[{"name":"body","in":"body",
				"schema":{"$ref":"#/definitions/UpdateRequest"}}],"responses":{}}}}`,
			`{"UpdateRequest":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		head: swagger(`{"/settings":{"put":{"parameters":[{"name":"body","in":"body",
				"schema":{"$ref":"#/definitions/UpdateRequest"}}],"responses":{}}}}`,
			`{"UpdateRequest":{"type":"object","properties":{"name":{"type":"string"},
				"youtubeConfigs":{"type":"array","items":{"$ref":"#/definitions/YoutubeConfig"}}}},
			"YoutubeConfig":{"type":"object","required":["customerIds","loginCustomerId","name"],"properties":{
				"customerIds":{"type":"array","maxItems":5000,"minItems":1,"uniqueItems":true,"items":{"type":"string"}},
				"loginCustomerId":{"type":"string"},"name":{"type":"string","maxLength":255}}}}`),
		want: "### PUT /settings · changed\n\n- Request body: field `youtubeConfigs` added (array&lt;object&gt;)\n" +
			"  - `customerIds` (array&lt;string&gt;, minItems 1, maxItems 5000, uniqueItems true)\n" +
			"  - `loginCustomerId` (string)\n  - `name` (string, maxLength 255)",
	},
	{
		name: "nested field removed lists only the parent",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"},
				"owner":{"type":"object","properties":{"id":{"type":"integer"}}}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		want: "### GET /pets · changed\n\n- Response `200`: field `owner` removed",
	},
	{
		name: "nested child added to existing parent",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"owner":{"type":"object","properties":{"id":{"type":"integer"}}}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"owner":{"type":"object","properties":{"id":{"type":"integer"},
				"name":{"type":"string"}}}}}}`),
		want: "### GET /pets · changed\n\n- Response `200`: field `owner.name` added (string)",
	},
	{
		name: "enum value added and removed",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"status":{"type":"string","enum":["new","old"]}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"status":{"type":"string","enum":["new","sold"]}}}}`),
		want: "### GET /pets · changed\n\n- Response `200`: field `status` value `old` removed\n" +
			"- Response `200`: field `status` value `sold` added",
	},
	{
		name: "parameter required changed",
		base: swagger(`{"/pets":{"get":{"parameters":[{"name":"limit","in":"query","type":"integer"}],
				"responses":{}}}}`, `{}`),
		head: swagger(`{"/pets":{"get":{"parameters":[{"name":"limit","in":"query","type":"integer","required":true}],
				"responses":{}}}}`, `{}`),
		want: "### GET /pets · changed\n\n- Parameter `limit` is now required",
	},
	{
		name: "definition rename yields no changes",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK",
				"schema":{"$ref":"#/definitions/Animal"}}}}}}`,
			`{"Animal":{"type":"object","properties":{"name":{"type":"string"}}}}`),
		want: "",
	},
}

var bodyParameterCases = []renderCase{
	{
		name: "body parameters merged into one object",
		base: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","description":"Pet name","required":true,"schema":{"type":"string"}},
			{"name":"tags","in":"body","schema":{"type":"array","items":{"type":"string"}}}],"responses":{}}}}`, `{}`),
		head: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","description":"Pet name","required":true,"schema":{"type":"string"}},
			{"name":"tags","in":"body","schema":{"type":"array","items":{"type":"string"}}},
			{"name":"age","in":"body","schema":{"type":"integer"}}],"responses":{}}}}`, `{}`),
		want: "### POST /pets · changed\n\n- Request body: field `age` added (integer)",
	},
	{
		name: "added endpoint renders merged body as object",
		base: swagger(`{}`, `{}`),
		head: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","required":true,"schema":{"type":"string"}},
			{"name":"age","in":"body","schema":{"type":"integer"}}],"responses":{}}}}`, `{}`),
		want: "### POST /pets · added\n\n**Request body** `object` (required)\n\n" +
			"```json\n{\n  \"name\": \"string\",\n  \"age\": 0\n}\n```",
	},
	{
		name: "refactor to one DTO body shows no added fields",
		base: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","required":true,"schema":{"type":"string"}},
			{"name":"age","in":"body","schema":{"type":"integer"}}],"responses":{}}}}`, `{}`),
		head: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"body","in":"body","required":true,"schema":{"$ref":"#/definitions/Pet"}}],"responses":{}}}}`,
			`{"Pet":{"type":"object","required":["name"],"properties":{"name":{"type":"string"},
			"age":{"type":"integer"}}}}`),
		want: "",
	},
	{
		name: "merged body is required when any parameter is",
		base: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","schema":{"type":"string"}},
			{"name":"age","in":"body","schema":{"type":"integer"}}],"responses":{}}}}`, `{}`),
		head: swagger(`{"/pets":{"post":{"parameters":[
			{"name":"name","in":"body","required":true,"schema":{"type":"string"}},
			{"name":"age","in":"body","schema":{"type":"integer"}}],"responses":{}}}}`, `{}`),
		want: "### POST /pets · changed\n\n- Request body is now required\n" +
			"- Request body: field `name` is now required",
	},
}

var constraintCases = []renderCase{
	{
		name: "field maxLength changed",
		base: swagger(`{"/pets":{"post":{"parameters":[{"name":"body","in":"body","schema":{"$ref":"#/definitions/Pet"}}],
			"responses":{}}}}`, `{"Pet":{"type":"object","properties":{"accessToken":{"type":"string","maxLength":255}}}}`),
		head: swagger(`{"/pets":{"post":{"parameters":[{"name":"body","in":"body","schema":{"$ref":"#/definitions/Pet"}}],
			"responses":{}}}}`, `{"Pet":{"type":"object","properties":{"accessToken":{"type":"string","maxLength":500}}}}`),
		want: "### POST /pets · changed\n\n- Request body: field `accessToken` maxLength changed from `255` to `500`",
	},
	{
		name: "response field minItems added",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"ids":{"type":"array","items":{"type":"integer"}}}}}`),
		head: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"ids":{"type":"array","minItems":1,"items":{"type":"integer"}}}}}`),
		want: "### GET /pets · changed\n\n- Response `200`: field `ids` minItems `1` added",
	},
	{
		name: "parameter maximum removed",
		base: swagger(`{"/pets":{"get":{"parameters":[{"name":"limit","in":"query","type":"integer","maximum":100}],
			"responses":{}}}}`, `{}`),
		head: swagger(`{"/pets":{"get":{"parameters":[{"name":"limit","in":"query","type":"integer"}],
			"responses":{}}}}`, `{}`),
		want: "### GET /pets · changed\n\n- Parameter `limit` maximum `100` removed",
	},
	{
		name: "added field and parameter list their keywords",
		base: swagger(`{"/pets":{"get":{"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{}}}`),
		head: swagger(`{"/pets":{"get":{"parameters":[{"name":"limit","in":"query","type":"integer","minimum":1,
			"maximum":100,"required":true}],"responses":{"200":{"description":"OK","schema":{"$ref":"#/definitions/Pet"}}}}}}`,
			`{"Pet":{"type":"object","properties":{"name":{"type":"string","maxLength":500,"pattern":"^a"}}}}`),
		want: "### GET /pets · changed\n\n- Parameter `limit` added (query, integer, minimum 1, maximum 100, required)\n" +
			"- Response `200`: field `name` added (string, maxLength 500, pattern ^a)",
	},
}

func TestRender(t *testing.T) {
	for _, tt := range slices.Concat(renderCases, bodyParameterCases, constraintCases) {
		t.Run(tt.name, func(t *testing.T) {
			got, err := changelog.Render(tt.base, tt.head)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
