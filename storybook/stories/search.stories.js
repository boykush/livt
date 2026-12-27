// The search window, opened over a page. The pages are written from the site's own
// template (internal/builder/components.go), where the states are listed, and carry a
// few made-up resources to search.
export default {
  title: "Components/Search",
  parameters: { docsHeight: "620px" },
};

export const Opened = { name: "開いたとき", args: { page: "search/opened.html" } };
export const WithResults = { name: "見つかったとき", args: { page: "search/with-results.html" } };
export const WithNothingFound = { name: "見つからないとき", args: { page: "search/with-nothing-found.html" } };
