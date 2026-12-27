---
title: livt と BDD - livt
---

# livt と BDD

## プラクティスと違うところ

### 定式化：実例マッピングをそのまま仕様にする

主流の BDD では、開発者とテスターがルールと具体例を feature file（Gherkin）に書き起こし、それが仕様になります。livt では実例マッピング形式の YAML ファイルが仕様で、[定式化](https://boykush.github.io/livt/demo/ubiquitous.html#bdd/formulation)はそのファイルを書き換えることです。feature file は要るならそこから生成するもので、今の livt はまだ生成しません。

PdM やデザイナーも、その後の疑問点の解消やルールの変更に実例マッピングとして加われるので、学習コストが下がります。

<!-- figure: 上にプラクティス、下に livt。プラクティス：実例マッピング →（開発者とテスターが書き起こす）→ feature file（Gherkin）（仕様、開発者・テスター）、feature file は開発とテストの手元に置かれる。livt：実例マッピング →（記録して書き換える）→ 実例マッピング形式の YAML（仕様、スリーアミーゴス）、そこから点線で feature file（要るなら生成）。PdM とデザイナーも、その後の疑問点の解消とルールの変更に加わる。 -->

### 合意：プルリクエストで合意する

プラクティスでは、ルールは会話の場で合意します。livt では、ルールの追加や変更をプルリクエストで提案し、マージすると合意になります。会話の場にいなかった人もレビューで加われ、誰がいつ合意したかがプルリクエストに残ります。

合意を待たずに進めたいルールは、[仮ルール](https://boykush.github.io/livt/demo/ubiquitous.html#bdd/provisional-rule)としてマージします。合意は、後のプルリクエストでします。

<!-- figure: 上は合意して進める道、下は合意の前に進める道。上：プルリクエスト（提案）→（マージ）→ ルール（合意した）。下：仮ルールのプルリクエスト →（マージ）→ 仮ルール（合意はまだ）→（後のプルリクエストで合意）→ ルール（合意した）。仮ルールは破線。 -->

### 自動化：AI エージェントに任せる

AI エージェントの進化で、合意したルールの自動化はエージェントに任せられるようになりました。テストピラミッドに沿うと、1つの実例マッピングのルールや具体例が、別々のレイヤや言語のテストで自動化されます。livt はそのための型とツールを CLI と AI プラグインとして渡します。テストはルールや具体例を livt URI で引用し、livt がその引用を集めて自動化レポートに出力します。

『Discovery』（日本語版 81〜82ページ）の自動化は、シナリオを実行できるテストにすることです。livt では、型や証明でルールを守ることも自動化に含めます。

<!-- figure: 1つの実例マッピングのルールと具体例を、バックエンド（Go）・フロントエンド（TypeScript）・E2E のテストが livt URI を `livt:automates` で引用し、livt（`livt automations`）がその引用を集めて自動化レポートに出力する。テストはこの例のための架空のもの。 -->

### ルール：ストーリーが終わっても生き続ける

『Formulation』（日本語版 127〜128ページ）では、完成したストーリーは削除し、仕様は機能ごとに整理します。

ユーザーストーリーは、価値を探索したときのスナップショットです。生き続けるのは、合意して自動化されたルールです。livt がルールをストーリーのもとに残すのは、どのストーリーから生まれたかを辿れるようにするためで、ストーリーが終わってもルールは生き続けます。

後のストーリーで違う決め方になったときは、新しいルールがそのストーリーから生まれ、元のルールは退役して新しいルールを指します。ユビキタス言語の用語に紐づくルールは、用語を使うどのストーリーにもまたがるので、[ドメインルール](https://boykush.github.io/livt/demo/ubiquitous.html#domain-rule)としてドメインのコードで約束します。

## BDD を学ぶなら

livt が描いているものの多くは、BDD コミュニティが練り上げて公開してきたものです。

- Dan North — [Introducing BDD](https://dannorth.net/introducing-bdd/)
- Matt Wynne — [Introducing Example Mapping](https://cucumber.io/blog/bdd/example-mapping-introduction/)
- Seb Rose — [Keep your scenarios BRIEF](https://cucumber.io/blog/bdd/keep-your-scenarios-brief/)
- Gáspár Nagy、Seb Rose — [The BDD Books](https://bddbooks.com/)：Discovery、Formulation（Leanpub に日本語版あり）
