# The NIH/BU WD-FAB as a microservice

To start the serverrun `go run main.go server`. These commands start the microservice at `localhost:3001`.

After starting the server, to view the API documentation go to http://localhost:3001/docs

Pass `neverwalks: true` when the wheelchair screener answer is "All the time;
I never walk". Keep `wheelchair` (wheelchair use) and `walkingdevice` (walking-aid
use) separate. `neverwalks` excludes items tagged with `diff.excluded.nw`, even
when `walkingdevice` is false. An omitted `neverwalks` defaults to false. The
field is stored with the respondent and returned in both session summaries and
response summaries. Exclusions are computed when the session is created, so the
caller must send the screener value in `POST /` for each new session.

The 4.0 bank marks all 21 explicit walking/running questions with `nw`, including
the walking-aid forms. Wheelchair and walking-aid use can both be true without
implying that the respondent never walks. Standing, crawling, and ladder items
such as PD456, PDR016, and PD462 remain separate content decisions.

Only configured scales are loaded. The leftover WC directory is not configured
in 4.0 and is not administered. The retained 4.0 WC items require wheelchair use
if that bank is explicitly configured. General transfer, carrying, grocery-cart, and
fare-card questions no longer have the unrelated mobility or car requirements
identified in the question/rule review.

# Example workflow

To create a new CAT session one needs to pass in respondent and session settings. See the following example:

```
curl -H 'Content-Type: application/json' \
    -d '{"car": true, "physical":true, "mental":true, "respondent_id": "some string here", "sex": 0, "wheelchair":true, "neverwalks":true, "walkingdevice":false}' \
    -X POST localhost:3001
```

As output you'll get the session information

```
{"session_id":"wdfab:dce41a4a-7df0-4070-b6ce-8bf3b795cde6","start_time":"2024-12-20T16:46:06.015495-05:00","expiration_time":"2024-12-21T16:46:06.015495-05:00","lang":0}

```

where by default each session expires after 24 hours. To make the rest of this
walkthrough copy-pasteable, save the session id in a shell variable. Either set
it by hand from the response above:

```
sid="wdfab:dce41a4a-7df0-4070-b6ce-8bf3b795cde6"
```

or capture it straight from the create call with `jq`:

```
sid=$(curl -s -H 'Content-Type: application/json' \
    -d '{"car": true, "physical":true, "mental":true, "respondent_id": "some string here", "sex": 0, "wheelchair":true, "neverwalks":true, "walkingdevice":false}' \
    -X POST localhost:3001 | jq -r .session_id)
echo "$sid"   # wdfab:dce41a4a-7df0-4070-b6ce-8bf3b795cde6
```

The session id contains a colon but can be used as-is in the URL path — no URL
encoding is needed. The remaining examples all reference `$sid`.

You can get the list of sessions from the GET method by calling `http://localhost:3001/sessions?active_only=true`  (or false if you want to get IDs for expired sessions as well that haven't been purged from Redis). This query yields the JSON data payload:

```
{
  "sessions": [
    {
      "session_id": "wdfab:2f1c48c0-c249-41a2-bba3-7c6a39fb9393",
      "start_time": "0001-01-01T00:00:00Z",
      "expiration_time": "2024-12-21T16:46:06.015495-05:00",
      "exclusions": []
    },
    {
      "session_id": "wdfab:71d16db1-7852-40df-b5fe-dbc4aefa3542",
      "start_time": "0001-01-01T00:00:00Z",
      "expiration_time": "2024-12-21T15:50:41.04796-05:00",
      "exclusions": []
    }
  ]
}
```

As of 2025/01/03, the backend has no automatic scale selection. 
The frontend is responsible for selecting a scale to present to the respondent.
The GET endpoint for retrieving the next item in a given scale is http://localhost:3001/{session_id}/{scale}/item. For example, to get the next item in the `CC` scale:

```
curl -s "http://localhost:3001/$sid/CC/item"
```

An example output from this endpoint is as follows:

```
{
  "item_name": "CC099",
  "question": "Are you able to think things through before making a decision?",
  "responses": {
    "1": {
      "text": "Yes, without difficulty",
      "value": 5
    },
    "2": {
      "text": "Yes, with a little difficulty",
      "value": 4
    },
    "3": {
      "text": "Yes, with some difficulty",
      "value": 3
    },
    "4": {
      "text": "Yes, with a lot of difficulty",
      "value": 2
    },
    "5": {
      "text": "Unable to do",
      "value": 1
    },
    "6": {
      "text": "I don't know",
      "value": 8
    }
  },
  "version": 4,
  "scale": "CC",
  "domain": "bh"
}
```

To record the response to this item, one needs to post to the http://localhost:3001/{session_id}/response endpoint with the following information:

```
{
  "domain": "bh",
  "scale": "CC",
  "value": 4,
  "item_name": "CC099"
}
```

for example:

```
curl -X 'POST' \
  "http://localhost:3001/$sid/response" \
  -H 'accept: */*' \
  -H 'Content-Type: application/json' \
  -d '{
  "domain": "bh",
  "item_name": "CC099",
  "scale": "CC",
  "value": 4
}'
```

will record a value of 4 for this item.

At any point one may GET http://localhost:3001/{session_id} to check the status of the session (to get scale scores). For example:

```
curl -s "http://localhost:3001/$sid"
```

Here is an illustrative mental-only session summary. Both session and response
summaries include `wheelchair`, `neverwalks`, and `walkingdevice`; all decile
arrays currently serialize as `null`. Numeric values below are illustrative.

```json
{
  "session": {
    "session_id": "wdfab:a27d7ec6-19ae-47ca-b743-a7b952cd7653",
    "start_time": "2026-08-13T10:14:02.115-04:00",
    "expiration_time": "2026-08-14T10:14:02.115-04:00",
    "responses": {
      "CC099": 4,
      "CC038": 2,
      "II094": 5
    },
    "physical": false,
    "mental": true,
    "car": true,
    "wheelchair": false,
    "transit": false,
    "neverwalks": false,
    "walkingdevice": false
  },
  "scores": {
    "bh": {
      "CC": {
        "mean": -0.812325,
        "std": 0.460756,
        "raw_mean": -0.79811,
        "raw_std": 0.451203,
        "adjusted_mean": 41.876748,
        "adjusted_std": 4.607557,
        "adjusted_raw_mean": 42.0189,
        "adjusted_raw_std": 4.51203,
        "deciles": null,
        "adjusted_deciles": null,
        "adjusted_raw_deciles": null
      },
      "ME": {
        "mean": 0.0,
        "std": 2.5,
        "raw_mean": 0.0,
        "raw_std": 2.5,
        "adjusted_mean": 50.0,
        "adjusted_std": 25.0,
        "adjusted_raw_mean": 50.0,
        "adjusted_raw_std": 25.0,
        "deciles": null,
        "adjusted_deciles": null,
        "adjusted_raw_deciles": null
      },
      "RS": {
        "mean": 0.0,
        "std": 2.5,
        "raw_mean": 0.0,
        "raw_std": 2.5,
        "adjusted_mean": 50.0,
        "adjusted_std": 25.0,
        "adjusted_raw_mean": 50.0,
        "adjusted_raw_std": 25.0,
        "deciles": null,
        "adjusted_deciles": null,
        "adjusted_raw_deciles": null
      },
      "SR": {
        "mean": 0.0,
        "std": 2.5,
        "raw_mean": 0.0,
        "raw_std": 2.5,
        "adjusted_mean": 50.0,
        "adjusted_std": 25.0,
        "adjusted_raw_mean": 50.0,
        "adjusted_raw_std": 25.0,
        "deciles": null,
        "adjusted_deciles": null,
        "adjusted_raw_deciles": null
      }
    }
  }
}
```
