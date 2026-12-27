// The search, on the home page and in the window over any other page. The pages
// are written from the site's own template (internal/builder/components.go), where
// the states are listed, and carry a few made-up resources to search.
export default {
  title: "Components/Search",
  parameters: { docsHeight: "620px" },
};

export const Home = { name: "ホームを開いたとき", args: { page: "search/home.html" } };
export const HomeWithResults = { name: "ホームで見つかったとき", args: { page: "search/home-with-results.html" } };
export const HomeWithNothingFound = { name: "ホームで見つからないとき", args: { page: "search/home-with-nothing-found.html" } };
export const Window = { name: "ほかのページの上に開いたとき", args: { page: "search/window.html" } };
