---
updatedAt: 2026-03-10T19:20:05.000Z
agentTools:
  projectIndex: https://docs.fullcircl.com/llms.txt
---

# UBOs

Get ultimate beneficial ownerships

Our UBO (Ultimate Beneficial Owner) endpoint helps you identify the individuals (or organizations if there are no individuals) who directly or indirectly have ownership in a company.

The default ownership threshold is to include all UBOs with 10% or more ownership, except when the highest ownership is below 10% in which case it is still included.

This endpoint has a limit of 100 UBOs. It will only bring more where there are strictly more than 100 UBOs who are top owners. This is an extremely rare case and it is common to manually review the UBOs in these instances.

### How do we do this?

Our algorithms connect ownership across companies within a corporate family to provide a true view of ownership. For example, if Amalie Bates owns 50% of Bricklayers Ltd and Bricklayers Ltd owns 60% of Scaffolding Ltd, then Amalie Bates owns 30% of Scaffolding Ltd.

Data provided from this endpoint includes:

* `degreeOfSeparation` -  the minimum number of steps, between the company and the UBO

* `anomalyCount` - where problems with the completeness or consistency of UBO data have been identified and their types:
  * `ownershipDataConflict`  - where Persons' of Significant Control (PSC) data and shareholder data do match or when total ownership exceeds 100%
  * `ownershipDataIncomplete`- where we have not been able to identify the individuals or companies who own a company due to data being unavailable

* `detectedCountries` - a deduplicated set of countries that have been found along the ownership path between the company and the UBO

### Understanding the response

Example response:

```Text json
{ 
 “countryCode”: “GB”, 
 “companyId”: “06999618", 
 “pagination”: { 
  “offset”: 0, 
  “limit”: 50, 
  “total”: 1 
 }, 
 “ownershipGroupSummary”: { 
  “ownershipDataIncomplete”: false, 
  “ownershipDataConflict”: false, 
  “anomalyCount”: 0 
 }, 
 “ubo”: [ 
  { 
   “Name”: “Peter Damian Kimmelman”, 
   “ownershipSummary”: { 
    “percentageRange”: { 
     “min”: 10, 
     “max”: 15 
    }, 
    “ownershipDataIncomplete”: false, 
    “ownershipDataConflict”: false, 
    “degreeOfSeparation”: 3, 
    “detectedCountries”: [“GB”, “US”] 
   }, 
   “exactMatches”: [ 
    { 
     “type”: “person”, 
     “person”: { 
      “honorific”: “Mr”, 
      “firstName”: “Peter”, 
      “middleName”: “Damian”, 
      “lastName”: “Kimmelman”, 
      “countryOfResidence”: “GB”, 
      “nationalities”: [ 
       { 
        “demonym”: “American”, 
        “countryCode”: “US” 
       } 
      ], 
      “dateOfBirth”: { 
       “year”: 1982, 
       “month”: 10 
      }, 
      “officerId”: “919801033” 
     }, 
     “company”: null 
    } 
   ], 
   “possibleMatches”: [], 
   “notMatched”: null 
  } 
 ] 
} 

```

The first part of the response is a `ownershipGroupSummary`. This indicates if there are any anomalies and what types of anomalies they are.

The second part of the response `ubo` provides the substance of the data. For each UBO identified we provide an `owenershipSummary` and distinguish between cases where there are`exactMatches`, `possibleMatches` and `notMatched`.

The `ownershipSummary` provides the ownership percentage as a range. This is because the PSC data we source is provided as a range and that's is sometimes the only available data. Where we can match both the PSC data and Shareholder data, we provide both a range and an exact number. When:

* PSC and Shareholder data **does not** conflict. e.g. Emma Elliotson owns 25-50% (PSC data) and 32% (shareholder data) then we supply the range as 32% to 32%
* PSC and Shareholder data **does** conflict e.g. Emma owns 12% rather than 32% (shareholder data) - it will be supplied as 12-50% and will be in the anomaly response.

When the data is complete and the UBO is a person, we match it to an `officerID`. This enables you to use any of the officer endpoints such as [Officer vitals](https://docs.fullcircl.com/reference/get_officer-officerid-format) to get richer data on the individual.

### What happens if anomalies are detected?

When the `anomalyCount` is greater than 0, it means that our algorithms have spotted issues in either the completeness or consistency of the data, or both. This typically occurs when the ownership is complex i.e. there are multiple intermediate parents, the group structure goes overseas etc.

If this occurs, then the company needs to be checked against our [UBO anomalies endpoint ](https://docs.fullcircl.com/reference/uboanomalies)to see the identified anomalous data. This is so that we can clearly mark out cases where we have strong reasons to believe the data we provide is not accurately detecting UBOs, especially in cases where the UBO endpoint is used as part of an automatic process.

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
      "name": "Ultimate Beneficial Ownership"
    }
  ],
  "paths": {
    "/company/{countryCode}/{companyId}/ubos.{format}": {
      "get": {
        "tags": [
          "Ultimate Beneficial Ownership",
          "Onboarding"
        ],
        "summary": "UBOs",
        "description": "Get ultimate beneficial ownerships",
        "operationId": "ubo/ubos",
        "parameters": [
          {
            "name": "countryCode",
            "in": "path",
            "description": "[ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code in lowercase.",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "companyId",
            "in": "path",
            "description": "Company registration number",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "format",
            "in": "path",
            "description": "Response format. Currently, only supported option is json.",
            "required": true,
            "schema": {
              "type": "string",
              "enum": [
                "json"
              ]
            }
          },
          {
            "name": "offset",
            "in": "query",
            "description": "Determines the 0-based index of the first element of the collection to be returned",
            "required": false,
            "schema": {
              "type": "integer",
              "default": 0
            }
          },
          {
            "name": "limit",
            "in": "query",
            "description": "Configures the maximum number of items from the collection to be returned in the given API call",
            "required": false,
            "schema": {
              "type": "integer",
              "default": 10
            }
          },
          {
            "name": "minimumOwnership",
            "in": "query",
            "description": "Only return matches that have a potential ownership higher than the threshold",
            "schema": {
              "maximum": 100,
              "minimum": 0,
              "type": "number",
              "format": "double",
              "default": 10
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Ultimate Beneficial Ownerships for a company.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/uboResponse"
                },
                "examples": {
                  "UBO Example": {
                    "value": {
                      "countryCode": "GB",
                      "companyId": "06999618",
                      "pagination": {
                        "offset": 0,
                        "limit": 2,
                        "total": 40
                      },
                      "groupSummary": {
                        "ownershipDataIncomplete": false,
                        "ownershipDataConflict": true,
                        "anomalyCount": 1,
                        "detectedCountries": [
                          "GB",
                          "US",
                          "MX",
                          "CJ"
                        ]
                      },
                      "ubo": [
                        {
                          "name": "Peter Damian Kimmelman",
                          "ownershipSummary": {
                            "ownershipPercentageRange": {
                              "min": 10,
                              "max": 25
                            },
                            "highestOwnership": true,
                            "ownershipDataIncomplete": false,
                            "ownershipDataConflict": false,
                            "degreeOfSeparation": 3,
                            "detectedCountries": [
                              "GB",
                              "US"
                            ]
                          },
                          "exactMatches": [
                            {
                              "type": "person",
                              "person": {
                                "honorific": "Mr",
                                "firstName": "Peter",
                                "middleName": "Damian",
                                "lastName": "Kimmelman",
                                "countryOfResidence": "GB",
                                "nationalities": [
                                  {
                                    "demonym": "American",
                                    "countryCode": "US"
                                  }
                                ],
                                "dateOfBirth": {
                                  "year": 1982,
                                  "month": 10
                                },
                                "officerId": "919801033"
                              }
                            }
                          ],
                          "possibleMatches": []
                        },
                        {
                          "name": "M & G PRUDENTIAL LIMITED",
                          "ownershipSummary": {
                            "ownershipPercentageRange": {
                              "min": 23.3,
                              "max": 23.3
                            },
                            "highestOwnership": false,
                            "ownershipDataIncomplete": false,
                            "ownershipDataConflict": false,
                            "degreeOfSeparation": 1,
                            "detectedCountries": [
                              "GB"
                            ]
                          },
                          "exactMatches": [],
                          "possibleMatches": []
                        }
                      ]
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Bad request",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Error"
                },
                "examples": {
                  "Example 400 Error": {
                    "value": {
                      "errorCode": "BAD_REQUEST",
                      "httpCode": 400,
                      "message": "Unsupported format 'foo'",
                      "timestamp": "2017-03-01T14:45:00+00:00"
                    }
                  }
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
      "company": {
        "properties": {
          "comapnyId": {
            "type": "string"
          },
          "countryCode": {
            "type": "string"
          },
          "name": {
            "type": "string"
          },
          "officialStatus": {
            "type": "string"
          },
          "simplifiedStatus": {
            "type": "string"
          }
        },
        "type": "object"
      },
      "person": {
        "properties": {
          "countryOfResidence": {
            "type": "string"
          },
          "dateOfBirth": {
            "properties": {
              "month": {
                "format": "int32",
                "type": "integer"
              },
              "year": {
                "format": "int32",
                "type": "integer"
              }
            },
            "type": "object"
          },
          "firstName": {
            "type": "string"
          },
          "honorific": {
            "type": "string"
          },
          "lastName": {
            "type": "string"
          },
          "middleName": {
            "type": "string"
          },
          "nationalities": {
            "items": {
              "properties": {
                "countryCode": {
                  "type": "string"
                },
                "demonym": {
                  "type": "string"
                }
              },
              "type": "object"
            },
            "type": "array"
          },
          "officerId": {
            "type": "string"
          }
        },
        "type": "object"
      },
      "uboResponse": {
        "properties": {
          "companyId": {
            "description": "Company Id",
            "type": "string"
          },
          "countryCode": {
            "description": "Country Code (e.g. gb, ie, fr)",
            "type": "string"
          },
          "groupSummary": {
            "properties": {
              "anomalyCount": {
                "format": "int32",
                "type": "integer"
              },
              "detectedCountries": {
                "items": {
                  "type": "string"
                },
                "type": "array"
              },
              "ownershipDataConflict": {
                "type": "boolean"
              },
              "ownershipDataIncomplete": {
                "type": "boolean"
              }
            },
            "type": "object"
          },
          "pagination": {
            "properties": {
              "limit": {
                "format": "int32",
                "type": "integer"
              },
              "offset": {
                "format": "int32",
                "type": "integer"
              },
              "total": {
                "format": "int32",
                "type": "integer"
              }
            },
            "type": "object"
          },
          "ubo": {
            "items": {
              "properties": {
                "exactMatches": {
                  "items": {
                    "properties": {
                      "company": {
                        "$ref": "#/components/schemas/company"
                      },
                      "person": {
                        "$ref": "#/components/schemas/person"
                      },
                      "type": {
                        "type": "string"
                      }
                    },
                    "type": "object"
                  },
                  "type": "array"
                },
                "name": {
                  "type": "string"
                },
                "ownershipSummary": {
                  "properties": {
                    "degreeOfSeparation": {
                      "format": "int32",
                      "type": "integer"
                    },
                    "detectedCountries": {
                      "items": {
                        "type": "string"
                      },
                      "type": "array"
                    },
                    "highestOwnership": {
                      "type": "boolean"
                    },
                    "ownershipDataConflict": {
                      "type": "boolean"
                    },
                    "ownershipDataIncomplete": {
                      "type": "boolean"
                    },
                    "percentageRange": {
                      "properties": {
                        "max": {
                          "format": "float",
                          "type": "number"
                        },
                        "min": {
                          "format": "float",
                          "type": "number"
                        }
                      },
                      "type": "object"
                    }
                  },
                  "type": "object"
                },
                "possibleMatches": {
                  "items": {
                    "properties": {
                      "company": {
                        "$ref": "#/components/schemas/company"
                      },
                      "person": {
                        "$ref": "#/components/schemas/person"
                      },
                      "type": {
                        "type": "string"
                      }
                    },
                    "type": "object"
                  },
                  "type": "array"
                }
              },
              "required": [
                "exactMatches",
                "name",
                "ownershipSummary"
              ],
              "type": "object"
            },
            "type": "array"
          }
        },
        "type": "object"
      }
    }
  },
  "x-readme": {
    "explorer-enabled": true,
    "proxy-enabled": true
  }
}
```