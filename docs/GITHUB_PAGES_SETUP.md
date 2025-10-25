# GitHub PagesでSwagger UIをホスティングする方法

このドキュメントでは、GitHub PagesでSwagger UIをホスティングする2つの方法を説明します：
1. **GitHub Actions を使った自動デプロイ（推奨）** - 自動化されたCI/CDパイプライン
2. **手動設定** - GitHub UIから直接設定

---

## 🚀 方法1: GitHub Actions を使った自動デプロイ（推奨）

### メリット
- ✅ mainブランチへのプッシュで自動デプロイ
- ✅ ファイルの検証を含む
- ✅ デプロイ状況の可視化
- ✅ 一貫性のあるデプロイプロセス

### セットアップ手順

#### 1. リポジトリの作成とプッシュ

```bash
# GitHubでリポジトリを作成後
git init
git add .
git commit -m "Initial commit with GitHub Actions workflow"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/architecture-todo-sample-go.git
git push -u origin main
```

#### 2. GitHub Pagesの有効化（GitHub Actions用）

1. GitHubでリポジトリを開く
2. **Settings** タブをクリック
3. 左側メニューの **Pages** をクリック
4. **Source** セクションで以下を設定：
   - **GitHub Actions** を選択（重要：「Deploy from a branch」ではなく）
5. 設定は自動的に保存されます

#### 3. ワークフローの実行確認

1. **Actions** タブをクリック
2. 「Deploy to GitHub Pages」ワークフローが表示され、実行されていることを確認
3. 初回のデプロイが自動的に開始されます

#### 4. デプロイ結果の確認

1. ワークフローが完了すると、緑色のチェックマークが表示されます
2. ワークフローの詳細を開くと、デプロイURLが表示されます：
   ```
   📍 Your Swagger UI is available at: https://YOUR_USERNAME.github.io/architecture-todo-sample-go/
   ```

### GitHub Actions ワークフローの機能

`.github/workflows/deploy-pages.yml` は以下の処理を自動実行します：

1. **ファイル検証**
   - `swagger.yaml` のYAML構文チェック
   - 必要なファイル（`index.html`、`swagger.yaml`）の存在確認

2. **アーティファクトのアップロード**
   - GitHub Pagesに必要なファイルをパッケージ化

3. **自動デプロイ**
   - GitHub Pagesへの自動デプロイ
   - デプロイURLの表示

### トラブルシューティング（GitHub Actions）

#### ワークフローが実行されない場合

- リポジトリの **Settings** → **Actions** → **General** で Actions が有効になっているか確認
- デフォルトブランチが `main` または `master` であることを確認

#### デプロイが失敗する場合

- **Actions** タブでエラーログを確認
- `swagger.yaml` の構文エラーがないか確認
- 必要なファイルがすべて存在するか確認

---

## 📝 方法2: 手動設定

### 1. リポジトリの作成とプッシュ

```bash
# GitHubでリポジトリを作成後
git init
git add .
git commit -m "Initial commit with Swagger UI"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/architecture-todo-sample-go.git
git push -u origin main
```

### 2. GitHub Pagesの有効化

1. GitHubでリポジトリを開く
2. **Settings** タブをクリック
3. 左側メニューの **Pages** をクリック
4. **Source** セクションで以下を設定：
   - **Deploy from a branch** を選択
   - **Branch**: `main` (または `master`)
   - **Folder**: `/ (root)`
5. **Save** をクリック

### 3. URLの更新

以下のファイルでユーザー名を実際のGitHubユーザー名に置換してください：

#### README.md
```markdown
# 変更前
https://your-username.github.io/architecture-todo-sample-go/

# 変更後（例）
https://yourgithubname.github.io/architecture-todo-sample-go/
```

#### index.html
```html
<!-- 変更前 -->
<a href="https://github.com/USERNAME/architecture-todo-sample-go" ...>

<!-- 変更後（例） -->
<a href="https://github.com/yourgithubname/architecture-todo-sample-go" ...>
```

### 4. 変更をプッシュ

```bash
git add README.md index.html
git commit -m "Update GitHub username in URLs"
git push
```

### 5. デプロイの確認

1. GitHubリポジトリの **Actions** タブでデプロイ状況を確認
2. デプロイ完了後（通常1-2分）、以下のURLでアクセス可能：
   ```
   https://YOUR_USERNAME.github.io/architecture-todo-sample-go/
   ```

## 🚀 公開されるファイル

GitHub Pagesで公開される主要ファイル：

- `index.html` - Swagger UIのメインページ
- `swagger.yaml` - OpenAPI仕様ファイル
- `_config.yml` - Jekyll設定（ビルド対象の制御）
- `.nojekyll` - Jekyll処理を無効化

## 📌 注意事項

### CORS制限について

GitHub Pagesから直接ローカルホストのAPIにアクセスする場合、CORS（Cross-Origin Resource Sharing）の制限により、ブラウザがリクエストをブロックする可能性があります。

**解決方法：**

1. **ローカルでテスト**: ローカルでindex.htmlを開いてテスト
2. **CORSヘッダーの設定**: APIサーバー側でGitHub PagesのURLを許可
3. **プロキシの使用**: 必要に応じてCORSプロキシを設定

### カスタムドメイン（オプション）

カスタムドメインを使用する場合：

1. リポジトリのルートに `CNAME` ファイルを作成
2. カスタムドメイン名を記載（例：`api-docs.yourdomain.com`）
3. DNSレコードを設定
4. GitHub Pagesの設定でカスタムドメインを有効化

## 🔍 トラブルシューティング

### ページが404エラーになる場合

- GitHub Pagesが有効になっているか確認
- デプロイが完了するまで数分待つ
- URLのスペルミスがないか確認

### swagger.yamlが読み込まれない場合

- ブラウザの開発者ツールでコンソールエラーを確認
- パスが正しいか確認（相対パス `./swagger.yaml`）
- キャッシュをクリアして再読み込み

### スタイルが適用されない場合

- インターネット接続を確認（CDNからCSSを読み込むため）
- ブラウザの開発者ツールでネットワークエラーを確認

## 🔄 GitHub Actions と 手動設定の比較

| 項目 | GitHub Actions | 手動設定（Deploy from a branch） |
|------|---------------|--------------------------------|
| **自動デプロイ** | ✅ プッシュ時に自動 | ❌ 手動でプッシュが必要 |
| **ファイル検証** | ✅ ワークフローで実施 | ❌ なし |
| **デプロイ状況** | ✅ Actionsタブで確認可能 | ⚠️ 設定ページでのみ確認 |
| **カスタマイズ** | ✅ ワークフローを編集可能 | ❌ 限定的 |
| **初期設定** | ⚠️ やや複雑 | ✅ シンプル |
| **CI/CD統合** | ✅ 可能 | ❌ 不可 |

## 📚 関連リンク

- [GitHub Pages公式ドキュメント](https://docs.github.com/en/pages)
- [GitHub Actions公式ドキュメント](https://docs.github.com/en/actions)
- [actions/deploy-pages](https://github.com/actions/deploy-pages)
- [Swagger UI公式サイト](https://swagger.io/tools/swagger-ui/)
- [OpenAPI Specification](https://swagger.io/specification/)