#!/usr/bin/env bash
# sudo [PREBUILT_DIR=...] [PREBUILT_DOCS_DIR=...] ./deploy.sh [服务名|--docs-only]
set -euo pipefail
cd "$(dirname "$0")"

state=$(git rev-parse --absolute-git-dir)/deploy
mkdir -p "$state"
exec 9>"$state/lock"
flock -n 9 || { echo "正在发布，请稍后再试" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

# 只同步清单列出的文件。先发送新资源，最后原子替换入口清单。
publish() {
  local kind=$1 src=$2 dst=public/$1
  local sync=(rsync -rcp --chmod=Du=rwx,Dgo=rx,Fu=rw,Fgo=r --files-from=-)
  mkdir -p "$dst"
  if [[ -s $dst/manifest.json && ! -e $state/$kind.json ]]; then
    node deploy/assets.mjs "$kind" "$dst" "$state/$kind.json"
  fi
  grep '^assets/' "$stage/$kind.list" | "${sync[@]}" "$src/" "$dst/"
  if [[ $kind == docs ]]; then
    grep -v '^assets/' "$stage/$kind.list" | "${sync[@]}" --delay-updates "$src/" "$dst/"
  fi
  local manifest
  manifest=$(mktemp "$dst/.manifest-XXXXXX")
  install -m 644 "$src/manifest.json" "$manifest"
  mv -f "$manifest" "$dst/manifest.json"
}

docs=${PREBUILT_DOCS_DIR:-}
if [[ -n $docs ]]; then
  node deploy/assets.mjs docs "$docs" > "$stage/docs.list"
fi
if [[ ${1:-} == --docs-only ]]; then
  [[ -n $docs ]] || { echo "请指定 PREBUILT_DOCS_DIR" >&2; exit 1; }
  publish docs "$docs"
  node deploy/assets.mjs docs public/docs "$state/docs.json"
  exit
fi

service=${1:-tealisle}
service=${service%.service}
user=$(systemctl show "$service" -p User --value)
go=$(systemctl show "$service" -p ExecStart --value | sed -n 's/^{ path=\([^ ;]*\).*/\1/p')
[[ $EUID == 0 && -n $user && $user != root && $go == */go && -x $go && -f .env ]] ||
  { echo "请使用 root 执行，并检查 $service 的运行账号、Go 路径和项目 .env" >&2; exit 1; }
[[ $(systemctl show "$service" -p WorkingDirectory --value) == "$PWD" ]] ||
  { echo "服务目录与当前项目不一致" >&2; exit 1; }

git diff --quiet HEAD || { echo "请先处理本地修改" >&2; exit 1; }
git fetch --tags origin main
revision=$(git rev-parse FETCH_HEAD)
git merge-base --is-ancestor HEAD "$revision" || { echo "当前分支无法快进到 origin/main" >&2; exit 1; }

cache="/var/cache/$service"
as_user=(runuser -u "$user" -- env -u GOROOT HOME="$cache")
run_go=("${as_user[@]}" CGO_ENABLED=0 GOFLAGS="-mod=readonly -buildvcs=false -trimpath" "$go")
chmod 711 "$stage"
install -d -m 700 -o "$user" "$stage/app"
git archive "$revision" -- . ':(exclude)docs' ':(exclude)mobile' ':(exclude)mini' | runuser -u "$user" -- tar -x -C "$stage/app"
(cd "$stage/app" && "${run_go[@]}" build -o /dev/null .)

build=${PREBUILT_DIR:-}
if [[ -z $build ]] && { [[ -e $state/build.pending || ! -s public/build/manifest.json ]] || ! git diff --quiet HEAD "$revision" -- admin resources/js resources/css lang public/pwa public/sw.js package.json package-lock.json; }; then
  (
    cd "$stage/app"
    npm=("${as_user[@]}" npm_config_cache="$cache/npm" npm_config_allow_remote=root npm)
    "${npm[@]}" ci --no-audit --no-fund --ignore-scripts
    "${npm[@]}" run build
  )
  build="$stage/app/public/build"
fi
if [[ -n $build ]]; then
  node deploy/assets.mjs build "$build" > "$stage/build.list"
  # 快进后若同步中断，重试时 Git 已经没有差异。
  touch "$state/build.pending"
fi

git merge --ff-only "$revision"
if [[ -n $build ]]; then
  publish build "$build"
fi
systemctl restart "$service"
"${run_go[@]}" run . admin:status --wait=45s
if [[ -n $build ]]; then
  rm "$state/build.pending"
fi
if [[ -n $docs ]]; then
  publish docs "$docs"
fi
for kind in build docs; do
  if [[ -s public/$kind/manifest.json ]]; then
    node deploy/assets.mjs "$kind" "public/$kind" "$state/$kind.json"
  fi
done
git log -1 --oneline
