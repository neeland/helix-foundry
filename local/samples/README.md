# Curated samples

A curated sample is a ready-made ontology draft that Foundry stores as a generation's result with no model called, the way it does for Acme Corp. Use one to load an ontology you wrote by hand or exported from another tool.

Put one file per sample here (or in the folder `FOUNDRY_SAMPLES_DIR` names): `<name>.json`.

```json
{
  "title": "South African insurance rules",
  "tables": ["instruments", "provisions"],
  "definition": { "format": "agent_bundle", "status": "done", "ontology_toml": "…", "mappings_toml": "…", "draft": {}, "questions": [], "summary": "…", "rules": {"count": 0, "evaluated": 0}, "usage": {} }
}
```

- `tables` are the tables the sample needs synced, all from one connector.
- `definition` is an `agent_bundle` definition. Write `{{table:<name>}}` wherever a table's source id belongs; Foundry fills it in for the connector the generation names.
- A definition with no `{{set}}` reads tables only. It is drafted from one connector and no document set, and it needs no AI provider.

Draft it with the API:

```
POST /v1/workspaces/{workspaceId}/foundry/ontologies/{ontologyId}:generate
{"sample": "<name>", "connectorIds": ["<connector id>"]}
```

The file is read on each request, so an edit is picked up by the next generation.

A sample's draft waits for review like any other: accept it (`POST …/ontologies/{ontologyId}:set-current` with its `versionId`), then load it (`POST …/ontologies/{ontologyId}/loads`). `loadWhenReady` is refused for samples, as it is for Acme Corp.
