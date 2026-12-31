#!/usr/bin/env bash
# 在已配置 go run . admin:start 的单机站点执行 sudo ./deploy.sh [服务名]
set -euo pipefail
cd "$(dirname "$0")"

service=${1:-tealisle}
service=${service%.service}
user=$(systemctl show "$service" -p User --value)
go=$(systemctl show "$service" -p ExecStart --value | sed -n 's/^{ path=\([^ ;]*\).*/\1/p')
[[ $EUID == 0 && -n $user && $user != root && $go == */go && -x $go && -f .env ]] ||
  { echo "请使用 root 执行，并检查 $service 的运行账号、Go 路径和项目 .env" >&2; exit 1; }
[[ $(systemctl show "$service" -p WorkingDirectory --value) == "$PWD" ]] ||
  { echo "服务目录与当前项目不一致" >&2; exit 1; }

exec 9>"/run/lock/$service-deploy.lock"
flock -n 9 || { echo "正在发布，请稍后再试" >&2; exit 1; }
git diff --quiet HEAD || { echo "请先处理本地修改" >&2; exit 1; }
git fetch --tags origin main
revision=$(git rev-parse FETCH_HEAD)
git merge-base --is-ancestor HEAD "$revision" || { echo "当前分支无法快进到 origin/main" >&2; exit 1; }

cache="/var/cache/$service"
as_user=(runuser -u "$user" -- env -u GOROOT HOME="$cache")
run_go=("${as_user[@]}" CGO_ENABLED=0 GOFLAGS="-mod=readonly -buildvcs=false -trimpath" "$go")
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
chown "$user" "$stage"
git archive "$revision" -- . ':(exclude)docs' ':(exclude)mobile' | runuser -u "$user" -- tar -x -C "$stage"
(cd "$stage" && "${run_go[@]}" build -o /dev/null .)

build=${PREBUILT_DIR:-}
if [[ -n $build ]]; then
  [[ -s $build/manifest.json && -d $build/assets ]] || { echo "前端构建目录不完整" >&2; exit 1; }
elif [[ ! -s public/build/manifest.json ]] || ! git diff --quiet HEAD "$revision" -- admin resources/js resources/css lang public/sw.js package.json package-lock.json; then
  (
    cd "$stage"
    npm=("${as_user[@]}" npm_config_cache="$cache/npm" npm_config_allow_remote=root npm)
    "${npm[@]}" ci --no-audit --no-fund --ignore-scripts
    "${npm[@]}" run build
  )
  build="$stage/public/build"
fi

if [[ -n $build ]]; then
  # 先同步带哈希的文件，保留已打开页面使用的原资源。
  mkdir -p public/build/assets
  rsync -rt --chmod=D755,F644 "$build/assets/" public/build/assets/
fi

git merge --ff-only "$revision"
if [[ -n $build ]]; then
  install -m 644 "$build/manifest.json" public/build/.manifest-new
  mv -f public/build/.manifest-new public/build/manifest.json
fi
systemctl restart "$service"
"${run_go[@]}" run . admin:status --wait=45s
git log -1 --oneline
