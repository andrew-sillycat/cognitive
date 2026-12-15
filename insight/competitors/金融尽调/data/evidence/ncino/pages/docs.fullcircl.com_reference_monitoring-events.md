---
updatedAt: 2026-11-30T12:55:58.000Z
agentTools:
  projectIndex: https://docs.fullcircl.com/llms.txt
---

# Monitoring Events

Monitor data across our Business Information Graph for change using customisable events. Events can be single data changes, or a collection of changes.

Examples:

1. A Director resigns
2. A Director resigns AND this is the 3rd resignation in 12 months
3. 2 Directors have resigned in 12 months AND there's been a new CCJ

<br />

All events will be returned within the conditions of your API call - however which events you're interested in and the parameters of these are fully customisable to you as a customer. Please discuss these with your ERM.

<br />

Notes:

* Request:
  * Company Registration Number (CRN)s:
    * Use the `CRNs` array to query specific companies by registration number. Make sure all CRNs contain 8 digits, including leading zeroes
    * Omit the `crns` field to retrieve events for all companies
  * Use the <Anchor target="_blank" href="https://docs.fullcircl.com/reference/event-categories-for-monitoring-events">GetEventCategories</Anchor> query to discover available `EventCategory` and `EventTypes` filters
  * The request body has a limit of 4,096 characters, including spaces and line breaks. If you are processing a larger list of CRNs, ensure that your request does not exceed this limit (ideally with some headroom) and batch your query into multiple smaller requests if required.
* Response:
  * The `EventEvidenceRows` structure in the response is dynamic and varies by event type
  * An empty `Events` array (ie no results matching the criteria in your request body) returns a 404 code. This indicates no matches, not an error
  * Track processed event `Id` values to avoid duplicate handling. See the Custom Response Examples to the right of this page for an example.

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
  "paths": {
    "/monitoringevents/findevents": {
      "post": {
        "description": "",
        "operationId": "get_v1MonitoringEventsFindEvents",
        "responses": {
          "200": {
            "description": "",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "ID": {
                      "type": "string",
                      "default": "Unique event identifier"
                    },
                    "name": {
                      "type": "string",
                      "default": "Event name"
                    },
                    "Description": {
                      "type": "string",
                      "default": "Event description"
                    },
                    "EventType": {
                      "type": "string",
                      "default": "Event type classification"
                    },
                    "EventCategory": {
                      "type": "string",
                      "default": "Category grouping"
                    },
                    "EventCategoryRGB": {
                      "type": "string",
                      "default": "Color code for UI"
                    },
                    "EntityId": {
                      "type": "string",
                      "default": "Associated entity ID"
                    },
                    "EntityType": {
                      "type": "string",
                      "default": "Company or Person"
                    },
                    "EventDate": {
                      "type": "string",
                      "format": "date-time",
                      "default": "Event timestamp"
                    },
                    "Priority": {
                      "type": "integer",
                      "description": "Priority level (1 = highest)"
                    },
                    "EventEvidenceGroups": {
                      "type": "array",
                      "items": {
                        "properties": {
                          "name": {
                            "type": "string",
                            "description": "Evidence group name"
                          },
                          "EventEvidenceGroupType": {
                            "type": "string",
                            "description": "Format type (e.g., Table)"
                          },
                          "EventEvidenceGroupColumns": {
                            "type": "array",
                            "default": "Column definitions",
                            "items": {
                              "type": "string"
                            }
                          },
                          "EventEvidenceRows": {
                            "type": "array",
                            "items": {
                              "type": "string"
                            }
                          }
                        },
                        "type": "object"
                      },
                      "description": "Supporting evidence"
                    }
                  },
                  "required": [
                    "ID"
                  ]
                },
                "examples": {
                  "OK": {
                    "summary": "OK",
                    "value": {
                      "Message": "string",
                      "Total": "integer",
                      "Events": [
                        {
                          "Id": "long",
                          "Name": "string",
                          "Description": "string",
                          "EventType": "string",
                          "EventCategory": "string",
                          "EventCategoryRGB": "string",
                          "EntityId": "long",
                          "EntityType": "enum[Company, Person]",
                          "EventDate": "datetime",
                          "Priority": "integer",
                          "EventEvidenceGroups": [
                            {
                              "Name": "string",
                              "EventEvidenceGroupType": "string",
                              "EventEvidenceGroupColumns": [
                                {
                                  "DataName": "string",
                                  "ColumnType": "string"
                                }
                              ],
                              "EventEvidenceRows": [
                                {
                                  "Change Date": "datetime",
                                  "Previous": "any",
                                  "Current": "any"
                                }
                              ]
                            }
                          ]
                        }
                      ]
                    }
                  },
                  "OK - EventEvidenceGroup": {
                    "summary": "OK - EventEvidenceGroup",
                    "value": {
                      "Message": "Events Data ready.",
                      "Total": 1,
                      "Events": [
                        {
                          "Id": 502611,
                          "Name": "Credit Turnover Increase",
                          "Description": "Credit Turnover Increased",
                          "EventType": "Positive Growth",
                          "EventCategory": "Opportunity",
                          "EventCategoryRGB": "#EA7812",
                          "EntityId": 19762026,
                          "EntityType": "Company",
                          "EventDate": "2025-03-07T16:59:52.7594103",
                          "Priority": 1,
                          "EventEvidenceGroups": [
                            {
                              "Name": "Credit Turnover Increase",
                              "EventEvidenceGroupType": "Table",
                              "EventEvidenceGroupColumns": [
                                {
                                  "DataName": "Change Date",
                                  "ColumnType": "Date"
                                },
                                {
                                  "DataName": "Previous",
                                  "ColumnType": "Currency"
                                },
                                {
                                  "DataName": "Current",
                                  "ColumnType": "Currency"
                                },
                                {
                                  "DataName": "% Change",
                                  "ColumnType": "Percentage"
                                }
                              ],
                              "EventEvidenceRows": [
                                {
                                  "Change Date": "2025-02-25T00:00:00",
                                  "Previous": 1040079,
                                  "Current": 1304328,
                                  "% Change": 25.4066277657755,
                                  "Currency": "GBP"
                                }
                              ]
                            }
                          ]
                        }
                      ]
                    }
                  }
                }
              }
            }
          },
          "500": {
            "description": "Internal Server Error",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "name": {
                      "type": "string"
                    }
                  },
                  "required": [
                    "name"
                  ]
                }
              }
            }
          }
        },
        "parameters": [
          {
            "in": "header",
            "name": "X-TENANT-ID",
            "schema": {
              "type": "string"
            },
            "description": "Tenant (customer) identifier"
          },
          {
            "in": "header",
            "name": "X-USER-ACCOUNT",
            "schema": {
              "type": "string"
            },
            "description": "User account identifier"
          },
          {
            "in": "header",
            "name": "X-SYSTEM-ID",
            "schema": {
              "type": "string"
            },
            "description": "System identifier"
          }
        ],
        "summary": "Monitoring Events",
        "requestBody": {
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "DateFrom": {
                    "type": "string",
                    "description": "Start date (YYYY-MM-DD)",
                    "format": "date"
                  },
                  "DateTo": {
                    "type": "string",
                    "description": "End date (YYYY-MM-DD)",
                    "format": "date"
                  },
                  "companyEntityId": {
                    "type": "array",
                    "description": "Internal company ID",
                    "items": {
                      "type": "string"
                    }
                  },
                  "crns": {
                    "type": "array",
                    "items": {
                      "type": "string"
                    },
                    "description": "Array of company registration numbers"
                  },
                  "eventCategories": {
                    "type": "array",
                    "description": "Filter by categories",
                    "items": {
                      "type": "string"
                    }
                  },
                  "eventTypes": {
                    "type": "array",
                    "items": {
                      "type": "string"
                    },
                    "description": "Filter by event types"
                  },
                  "priorities": {
                    "type": "array",
                    "items": {
                      "type": "string"
                    }
                  },
                  "limit": {
                    "type": "integer",
                    "default": "50"
                  },
                  "offset": {
                    "type": "integer",
                    "default": "0"
                  }
                },
                "required": [
                  "DateTo",
                  "DateFrom",
                  "limit"
                ]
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
    }
  },
  "x-readme": {
    "explorer-enabled": true,
    "proxy-enabled": true
  }
}
```