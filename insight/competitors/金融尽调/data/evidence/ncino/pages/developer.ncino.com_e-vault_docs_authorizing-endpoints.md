---
updatedAt: 2026-07-14T18:20:03.000Z
agentTools:
  projectIndex: https://developer.ncino.com/e-vault/llms.txt
---

# Authorizing Endpoints

After an API credential is provisioned, it needs to be authorized to access specific endpoints.  An API credential will only be permitted to interact with endpoints and methods it is authorized to access.  Authorization is set at the method and endpoint level for each set of credentials.

To authorize endpoints for a specific set of credentials, go to the Org settings and click on the API Integration. Slide the toggle for "Active". Make sure to click "Save" at the bottom of the page.

![](https://files.readme.io/00c66d6e46accceb4b02409a566badfcb3bfa9bb87ffb110456ff4702378f556-image.png)

## Enabling Endpoints

A list of available endpoints will be displayed, each with the possible methods which are available.&#x20;

To enable a specific method for an endpoint toggle the slider on.  Disabling a specific method can be done by toggling the slider off.

![](https://files.readme.io/31cfa3d7ca644b218413d5d3c9d4a9ddcdd96d9840c6f5e7d8546fba5943dba4-image.png)

<br />

<Callout icon="📘" theme="info">
  ### All authorization changes will be saved immediately and will be used upon the next request for a token, utilizing the API key and secret associated with the credentials.
</Callout>

<br />