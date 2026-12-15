---
updatedAt: 2026-03-10T19:20:05.000Z
agentTools:
  projectIndex: https://docs.fullcircl.com/llms.txt
---

# KYC - Monitored search - retrieve differences

# OpenAPI definition

```json
{
  "openapi": "3.0.3",
  "info": {
    "version": "4.9.37",
    "title": "FullCircl API v4",
    "description": "FullCircl v4 API"
  },
  "servers": [
    {
      "url": "https://duedil.io/v4",
      "description": "live"
    },
    {
      "url": "https://duedil.io/v4/preview",
      "description": "preview"
    }
  ],
  "security": [
    {
      "ApiKeyAuth": []
    }
  ],
  "tags": [
    {
      "name": "Onboarding"
    },
    {
      "name": "PEPs, Sanctions and AM"
    }
  ],
  "paths": {
    "/comply-advantage/search/{search_id}/monitor/differences.{format}": {
      "parameters": [
        {
          "$ref": "#/components/parameters/responseFormatParam"
        },
        {
          "$ref": "#/components/parameters/complyAdvSearchIdPath"
        }
      ],
      "get": {
        "operationId": "complyAdvantageMonitoredSearchDifferences",
        "tags": [
          "PEPs, Sanctions and AM",
          "Onboarding"
        ],
        "summary": "KYC - Monitored search - retrieve differences",
        "responses": {
          "200": {
            "description": "_",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ComplyAdvSearchMonitorDifferenceResponseWrapper"
                }
              }
            }
          },
          "default": {
            "description": "_",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Error"
                }
              }
            }
          }
        }
      }
    }
  },
  "components": {
    "securitySchemes": {
      "ApiKeyAuth": {
        "in": "header",
        "name": "X-AUTH-TOKEN",
        "type": "apiKey"
      }
    },
    "schemas": {
      "Error": {
        "additionalProperties": false,
        "properties": {
          "errorCode": {
            "enum": [
              "ACCESS_DENIED",
              "ACCESS_TOKEN_OVER_QUOTA",
              "API_UNAVAILABLE",
              "BAD_REQUEST",
              "CALLCREDIT_IDENTITY_CHECK_OVER_QUOTA",
              "INVALID_CALLCREDIT_REQUEST",
              "COMPANY_CHECK_OVER_QUOTA",
              "CREDIT_REPORT_OVER_QUOTA",
              "ENDPOINT_UNAVAILABLE",
              "FORBIDDEN",
              "INTERNAL_ERROR",
              "INVALID_SEARCH_FILTERS",
              "METHOD_NOT_ALLOWED",
              "NOT_FOUND",
              "OVER_QPS_RATE",
              "PEPS_AND_SANCTIONS_OVER_QUOTA",
              "SUSPENDED",
              "UNAUTHORISED",
              "UNAUTHORISED_DURING_EVALUATION",
              "UNSUPPORTED_FORMAT",
              "UNSUPPORTED_COUNTRY_CODE"
            ],
            "type": "string"
          },
          "httpCode": {
            "format": "int32",
            "type": "integer"
          },
          "message": {
            "type": "string"
          },
          "timestamp": {
            "format": "date-time",
            "type": "string"
          }
        },
        "required": [
          "errorCode",
          "httpCode",
          "message",
          "timestamp"
        ],
        "type": "object"
      },
      "ComplyAdvAmlTypes": {
        "description": "- Sanctions, Warnings, Fitness & Probity\n- PEPs Class 1 to Class 4\n- Adverse Media split into different categories\n",
        "items": {
          "enum": [
            "sanction",
            "warning",
            "fitness-probity",
            "pep",
            "pep-class-1",
            "pep-class-2",
            "pep-class-3",
            "pep-class-4",
            "adverse-media",
            "adverse-media-financial-crime",
            "adverse-media-violent-crime",
            "adverse-media-sexual-crime",
            "adverse-media-terrorism",
            "adverse-media-fraud",
            "adverse-media-narcotics",
            "adverse-media-general",
            "adverse-media-v2",
            "adverse-media-v2-property",
            "adverse-media-v2-financial-aml-cft",
            "adverse-media-v2-fraud-linked",
            "adverse-media-v2-narcotics-aml-cft",
            "adverse-media-v2-violence-aml-cft",
            "adverse-media-v2-terrorism",
            "adverse-media-v2-cybercrime",
            "adverse-media-v2-general-aml-cft",
            "adverse-media-v2-regulatory",
            "adverse-media-v2-financial-difficulty",
            "adverse-media-v2-violence-non-aml-cft",
            "adverse-media-v2-other-financial",
            "adverse-media-v2-other-serious",
            "adverse-media-v2-other-minor"
          ],
          "uniqueItems": true
        },
        "type": "array"
      },
      "ComplyAdvMonitorChangeType": {
        "enum": [
          "added",
          "removed",
          "updated"
        ],
        "type": "string"
      },
      "ComplyAdvSearchMonitorDifference": {
        "additionalProperties": false,
        "properties": {
          "action": {
            "$ref": "#/components/schemas/ComplyAdvMonitorChangeType"
          },
          "listingTypes": {
            "$ref": "#/components/schemas/ComplyAdvAmlTypes"
          },
          "name": {
            "type": "string"
          },
          "sources": {
            "items": {
              "type": "string"
            },
            "type": "array"
          },
          "updates": {
            "additionalProperties": false,
            "properties": {
              "listingTypes": {
                "additionalProperties": false,
                "properties": {
                  "added": {
                    "$ref": "#/components/schemas/ComplyAdvAmlTypes"
                  },
                  "removed": {
                    "$ref": "#/components/schemas/ComplyAdvAmlTypes"
                  }
                },
                "type": "object"
              },
              "sources": {
                "additionalProperties": false,
                "properties": {
                  "added": {
                    "items": {
                      "type": "string"
                    },
                    "type": "array"
                  },
                  "removed": {
                    "items": {
                      "type": "string"
                    },
                    "type": "array"
                  }
                },
                "type": "object"
              }
            },
            "type": "object"
          }
        },
        "type": "object"
      },
      "ComplyAdvSearchMonitorDifferenceResponseWrapper": {
        "additionalProperties": false,
        "properties": {
          "differenceCount": {
            "type": "integer"
          },
          "differences": {
            "items": {
              "$ref": "#/components/schemas/ComplyAdvSearchMonitorDifference"
            },
            "type": "array"
          },
          "searchId": {
            "format": "uuid",
            "type": "string"
          }
        },
        "required": [
          "searchId",
          "differenceCount",
          "differences"
        ],
        "type": "object"
      }
    },
    "parameters": {
      "responseFormatParam": {
        "description": "Response format. Currently, only supported option is json.",
        "in": "path",
        "name": "format",
        "required": true,
        "schema": {
          "enum": [
            "json"
          ],
          "type": "string"
        }
      },
      "complyAdvSearchIdPath": {
        "description": "Unique and stable identifier",
        "in": "path",
        "name": "search_id",
        "required": true,
        "schema": {
          "format": "uuid",
          "type": "string"
        }
      }
    }
  },
  "x-readme": {
    "explorer-enabled": true,
    "proxy-enabled": true
  }
}
```