# colruyt-products-scraper

An application written in Go that scrapes Colruyt's API to retrieve all product listings. 

Data is scraped every day by a self-hosted orchestrator (see [Scheduling](#scheduling)) and stored as JSON files in an S3-compatible bucket. Part of it is public for everyone to use, see [Public data](#public-data).

I wanted to create this because I find it very interesting to know which products have risen by how much in price, and to know when to possibly look for a cheaper alternative.

All data is also stored in a PostgreSQL database. This one is however not publicly available (for now) because of possible cost implications.

A frontend to display all the data can be found at: https://colruyt-prijzen.nasaj.be/ - source: https://github.com/BelgianNoise/colruyt-price-history

# Public data

All files live in the bucket `colruyt-data` at **https://s3.nasaj.be/colruyt-data/**. Every folder has one subfolder per Colruyt store, named after the store's place ID (for example `605`).

```
colruyt-data/
├── products/<place-id>/             public: list + download
│   └── 2026-12-02-08-00-00.json     one full product dump per scrape, named after the scrape time (UTC)
└── promotions/<place-id>/           public: list + download
    └── 100625COLR_2026-12-16.json   one file per promotion, named after its ID and start date (older files: ID only)
```

Download a file directly, no credentials needed:

```bash
curl https://s3.nasaj.be/colruyt-data/products/605/2026-12-23-08-30-51.json
```

List the product dumps of a store (an S3 `ListObjectsV2` XML response, max 1000 keys per page; use `continuation-token` for the next page), or use any S3 client without credentials:

```bash
curl "https://s3.nasaj.be/colruyt-data?list-type=2&prefix=products/605/"
aws s3 ls s3://colruyt-data/products/605/ --endpoint-url https://s3.nasaj.be --no-sign-request
```

# Scheduling

Everything runs in one Docker container, `cps serve` (see `deploy/`). It reads the stores and their schedules from PostgreSQL (`scraper.store` and `scraper.schedule`, see `sql/schemas_orchestrator.sql`), checks every minute which schedules are due, and runs each due one as an execution. Every execution is logged in `scraper.execution`, with its statistics.

An execution:
1. scrapes the products, saves the raw dump to the bucket and loads the products and prices into the database,
2. does the same for the promotions,
3. recalculates the 30-day average and best price of every product (`sql/best_prices.sql`).

Due schedules are queued in `scraper.execution` (status `queued`), so the queue survives a restart. Missed runs are not caught up, at most `MAX_PARALLEL_EXECUTIONS` executions run at the same time, and an execution is stopped after `EXECUTION_TIMEOUT`.

Start an execution by hand:

```bash
docker exec cps-orchestrator cps scrape -place-id 605
```

Every night at midnight (Belgian time) the product photos that are not in the bucket yet are saved to `images/`: the original, and a cutout without the white background. Change this with `IMAGE_PROCESSING_JOB_CRON`, or turn it off with `IMAGE_PROCESSING_JOB_ENABLED=false`. By hand:

```bash
docker exec cps-orchestrator cps process-images
```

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
