const WORKFLOWS_URL =
  "https://api.github.com/repos/BelgianNoise/colruyt-products-scraper/actions/workflows";

// Comma-separated list from a wrangler.toml var, e.g. "605, 710" -> ["605", "710"].
function parseIds(value) {
  return (value || "")
    .split(",")
    .map((id) => id.trim())
    .filter(Boolean);
}

async function dispatch(env, workflow, placeId) {
  const res = await fetch(`${WORKFLOWS_URL}/${workflow}/dispatches`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${env.GH_TOKEN}`,
      Accept: "application/vnd.github+json",
      "X-GitHub-Api-Version": "2022-11-28",
      "User-Agent": "colruyt-scheduler",
    },
    body: JSON.stringify({ ref: "main", inputs: { place_id: placeId } }),
  });
  if (!res.ok) {
    return `${workflow} ${placeId}: ${res.status} ${await res.text()}`;
  }
  return null;
}

export default {
  async scheduled(event, env, ctx) {
    const jobs = [
      ...parseIds(env.PIPELINE_PLACE_IDS).map((id) => ["pipeline.yaml", id]),
      ...parseIds(env.SCRAPE_COMPARE_PLACE_IDS).map((id) => ["scrape-compare.yaml", id]),
    ];
    if (jobs.length === 0) {
      throw new Error("PIPELINE_PLACE_IDS and SCRAPE_COMPARE_PLACE_IDS are both empty");
    }

    const failures = [];
    for (const [workflow, placeId] of jobs) {
      const failure = await dispatch(env, workflow, placeId);
      if (failure) failures.push(failure);
    }

    if (failures.length > 0) {
      throw new Error(`Workflow dispatch failed for ${failures.join("; ")}`);
    }
  },
};
