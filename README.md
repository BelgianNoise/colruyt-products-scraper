# colruyt-products-scraper

An application written in Go that scrapes Colruyt's API to retrieve all product listings. 

Data is scraped every day by Github Actions workflows, triggered by a Cloudflare Worker cron (see [Scheduling](#scheduling)), and stored as JSON files in an S3-compatible bucket. Part of it is public for everyone to use, see [Public data](#public-data).

I wanted to create this because I find it very interesting to know which products have risen by how much in price, and to know when to possibly look for a cheaper alternative.

All data is also stored in a PostgreSQL database. This one is however not publicly available (for now) because of possible cost implications.

A frontend to display all the data can be found at: https://colruyt-prijzen.nasaj.be/ - source: https://github.com/BelgianNoise/colruyt-price-history

# Public data

All files live in the bucket `colruyt-data` at **https://s3.nasaj.be/colruyt-data/**. Every folder has one subfolder per Colruyt store, named after the store's place ID (for example `605`).

```
colruyt-data/
├── products/<place-id>/             public: list + download
│   └── 2026-12-02-08-00-00.json     one full product dump per scrape, named after the scrape time (UTC)
├── drastische-dalers/<place-id>/    public: download
│   ├── dd.json                      biggest price drops since the previous day
│   └── dd-mini.json                 top 10 of dd.json
├── sterkste-stijgers/<place-id>/    public: download
│   ├── ss.json                      biggest price increases since the previous day
│   └── ss-mini.json                 top 10 of ss.json
├── prettige-prijzen/<place-id>/     public: download
│   ├── pp.json                      products at least 5% below their 30-day average price
│   ├── pp-mini.json                 top 10 of pp.json
│   ├── pp-changes.json              deals that are new (or got >5% better) since the previous run
│   └── pp-changes-mini.json         top 10 of pp-changes.json
├── promotions/<place-id>/           not public (one file per promotion)
└── price-changes/<place-id>/        not public (cached comparisons)
```

Download a file directly, no credentials needed:

```bash
curl https://s3.nasaj.be/colruyt-data/drastische-dalers/605/dd-mini.json
```

List the product dumps of a store (an S3 `ListObjectsV2` XML response, max 1000 keys per page; use `continuation-token` for the next page), or use any S3 client without credentials:

```bash
curl "https://s3.nasaj.be/colruyt-data?list-type=2&prefix=products/605/"
aws s3 ls s3://colruyt-data/products/605/ --endpoint-url https://s3.nasaj.be --no-sign-request
```

Only listing inside `products/` is allowed; the other public folders can be downloaded but not listed (their file names are fixed, see above).

# Scheduling

Github's own `schedule:` trigger is unreliable (runs get delayed for hours or dropped), so the workflows only have `workflow_dispatch:`. Runs are triggered by the Cloudflare Worker in `scheduler/`, which calls the workflow dispatch API every day at 08:00 UTC, once per store (see `scheduler/wrangler.toml`):

| Store list | Workflow | Steps |
|---|---|---|
| `PIPELINE_PLACE_IDS` | `Pipeline` (`pipeline.yaml`) | scraper → comparer, inserter (database) → pp |
| `SCRAPE_COMPARE_PLACE_IDS` | `Scrape and Compare` (`scrape-compare.yaml`) | scraper → comparer (no database) |

Every workflow takes a required `place_id` input, so any of them can also be started by hand from the Actions tab. The comparer needs a dump from the previous day, so it fails on a store's first day.

The Worker needs a [fine-grained personal access token](https://github.com/settings/personal-access-tokens) scoped to only this repository, with the **Actions: Read and write** permission.

Deploy from `scheduler/`:

```bash
cd scheduler
npx wrangler secret put GH_TOKEN
npx wrangler deploy
```

> [!IMPORTANT]  
> The token expires. When it does, the dispatch fails (visible in the Worker's logs in the Cloudflare dashboard) and no runs are triggered: create a new token and run `npx wrangler secret put GH_TOKEN` again.

# Anti-Bot protections and how to beat them

Disclaimer: I am no expert on anti bot protection.

The Colruyt API implements some very common anti scraping mechanisms like `rate limiting`, but it also enforces extra rules based on cookies and sessions which I do not fully understand yet.

The rate limiting also depends on whether you are `an unknown user`, `a user with a session` or `an authenticated user`.
- **Unknown user**: Your IP will be put on a block list for x amount of time after about 10-20 direct API requests. Yikes.
- **user with a session**: You have increased rate limiting, but after a while you will be served the bot detection page and denied access with the session. (No IP ban)
- **authenticated user**: Besides some more increased rate limiting, I did not see any big difference compared to the `user with a session`.

Moral of the story: You are being rate limited to a speed that would not interfere with regular internet browsing. In my opinion, this is way too slow for me to even consider this a viable option for scraping.

Here are a couple ways you can try to circumvent the anti bot measurements:

- **Proxies**: Sending all requests through a large enough pool of rotating proxies is a great solution to the problem. I sed proxies for a long time, after which the Colruyt product API changed and my proxy bill went from $0.50/mo to $5/mo. I didn't want to shell out this money at the time.
   - **Private Proxies**: Use private/paid proxies for the best result. Choice between `datacenter` and `residential` IPs, where `residential` cost way more but is the most effective. (I used [Bright Data](https://brightdata.com/))
   - **Public Proxies**: Some private proxy providers offer a rotating list of free SSL proxies for you to use, you could simply scrape these web pages and use the free proxies as such. (Free proxies are very hit or miss, I moved away from this rather quickly)
- (Currently in use) **Clean sessions**: Spin up a headless browser, navigate to colruyt.be and let their session management and cookies do their thing. After this, use this close the browser and use its state to convince the API you are that browser. When you reach your limit (which can happen rather quickly, and is very unpredictable), just restart teh whole headless browser shenanigans.
- (unverified) [**Amazon API Gateway**](https://aws.amazon.com/api-gateway/): If I understand correctly, this mimmicks a private proxy with datacenter IPs. You can simply send your request to their service and it will send it out through their servers. While it does not really boast or advertise the rotating IPs, API Gateway should still rotate their IPs, unless asked not to.
 
> [!NOTE]  
> All this is considering you are sending along the correct `X-CG-APIKEY` header with every request. You can find this key in one of the json files that is retrieved on page load, or just in your network tab when the browser requests data, I am going to let you look for it.
> This key hasn't changed since I started this project, so if you are feeling lazy, jsut hardcode it in.
