#!/usr/bin/env bash
# sudo [PREBUILT_DIR=...] [PREBUILT_DOCS_DIR=...] [PREBUILT_HOT_DIR=...] ./deploy.sh [服务名|--docs-only|--hot-only]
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
    # 首次接管时尽量保留上一版，残缺的旧资源不能阻止新版本修复。
    node deploy/assets.mjs "$kind" "$dst" "$state/$kind.json" ||
      echo "旧 $kind 清单无法接管，将从本次发布开始记录" >&2
  fi
  grep '^assets/' "$stage/$kind.list" | "${sync[@]}" "$src/" "$dst/"
  if [[ $kind == docs ]]; then
    grep -v '^assets/' "$stage/$kind.list" | "${sync[@]}" --delay-updates "$src/" "$dst/"
  fi
  local manifest
  manifest=$(mktemp "$dst/.manifest-XXXXXX")
  install -m 644 "$src/manifest.json" "$manifest"
  mv -f "$manifest" "$dst/manifest.json"
  node deploy/assets.mjs "$kind" "$dst" "$state/$kind.json"
}

hot=${PREBUILT_HOT_DIR:-}
if [[ ${1:-} == --hot-only ]]; then
  [[ -n $hot ]] || { echo "请指定 PREBUILT_HOT_DIR" >&2; exit 1; }
  node deploy/hot.mjs "$hot"
  if [[ -e $state/hot.pending ]]; then rm "$state/hot.pending"; fi
  exit
fi

docs=${PREBUILT_DOCS_DIR:-}
if [[ -n $docs ]]; then
  node deploy/assets.mjs docs "$docs" > "$stage/docs.list"
fi
if [[ ${1:-} == --docs-only ]]; then
  [[ -n $docs ]] || { echo "请指定 PREBUILT_DOCS_DIR" >&2; exit 1; }
  publish docs "$docs"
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
npm=("${as_user[@]}" npm_config_cache="$cache/npm" npm_config_allow_remote=root npm)
chmod 711 "$stage"
install -d -m 700 -o "$user" "$stage/app"
git archive "$revision" -- . ':(exclude)docs' ':(exclude)mini' | runuser -u "$user" -- tar -x -C "$stage/app"
(cd "$stage/app" && "${run_go[@]}" build -o /dev/null .)

build=${PREBUILT_DIR:-}
shared=(admin/src/reverb.ts resources/js lang public/pwa package.json package-lock.json)
if [[ -z $build ]] && { [[ -e $state/build.pending || ! -s public/build/manifest.json ]] || ! git diff --quiet HEAD "$revision" -- admin resources/css public/sw.js "${shared[@]}"; }; then
  build="$stage/app/public/build"
fi

# 原生层变更需要重新分发安装包。普通后端发布不触发移动端构建。
version=
if ! git diff --quiet HEAD "$revision" -- mobile/android mobile/ios mobile/capacitor.config.ts mobile/package{,-lock}.json; then
  echo "App 原生工程或依赖已变更，请发布完整安装包" >&2
  [[ -z $hot ]] || exit 1
  if [[ -e $state/hot.pending ]]; then rm "$state/hot.pending"; fi
elif [[ -z $hot && -f mobile/keys/private.pem ]] && { [[ -e $state/hot.pending ]] || ! git diff --quiet HEAD "$revision" -- mobile "${shared[@]}"; }; then
  version=${HOT_VERSION:-$(git tag --points-at "$revision" --sort=-v:refname | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ {print substr($0,2); exit}')}
  if [[ -z $version ]]; then
    echo "尚无正式版本标签，暂缓 App 热更新。也可指定 HOT_VERSION" >&2
    touch "$state/hot.pending"
  fi
fi
if [[ $build == "$stage/app/public/build" || -n $version ]]; then
  (
    cd "$stage/app"
    "${npm[@]}" ci --no-audit --no-fund --ignore-scripts
    if [[ $build == "$PWD/public/build" ]]; then "${npm[@]}" run build; fi
  )
fi
if [[ -n $version ]]; then
  (cd "$stage/app" && "${npm[@]}" --prefix mobile ci --no-audit --no-fund --ignore-scripts)
  install -d -m 700 -o "$user" "$stage/app/mobile/keys"
  install -m 600 -o "$user" mobile/keys/{public,private}.pem "$stage/app/mobile/keys/"
  if [[ -f mobile/.env.local ]]; then install -m 600 -o "$user" mobile/.env.local "$stage/app/mobile/"; fi
  (cd "$stage/app" && HOT_VERSION="${version#v}" "${npm[@]}" run build:hot)
  hot="$stage/app/mobile/build/hot"
fi
if [[ -n $hot ]]; then
  node deploy/hot.mjs "$hot" --check
  touch "$state/hot.pending"
fi
if [[ -n $build ]]; then
  node deploy/assets.mjs build "$build" > "$stage/build.list"
  # 快进后若同步中断，重试时 Git 已经没有差异。
  touch "$state/build.pending"
fi

git merge --ff-only "$revision"
if [[ -n $build ]]; then
  publish build "$build"
  rm "$state/build.pending"
fi
systemctl restart "$service"
"${run_go[@]}" run . admin:status --wait=45s
if [[ -n $hot ]]; then
  node deploy/hot.mjs "$hot"
  rm "$state/hot.pending"
fi
if [[ -n $docs ]]; then
  publish docs "$docs"
fi
git log -1 --oneline
