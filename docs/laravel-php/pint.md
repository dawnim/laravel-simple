# Pint

- [简介](#introduction)
- [安装](#installation)
- [跑步Pint](#running-pint)
- [配置Pint](#configuring-pint)
    - [预设](#presets)
    - [规则](#rules)
    - [排除文件/文件夹](#excluding-files-or-folders)
- [持续集成](#continuous-integration)
    - [GitHub 操作](#running-tests-on-github-actions)

<a name="introduction"></a>
## 简介

[Laravel Pint](https://github.com/laravel/pint)是一个针对极简主义者的固执己见的PHP代码风格修复程序。 Pint建立在[PHP CS修复器](https://github.com/FriendsOfPHP/PHP-CS-Fixer)之上，可以轻松确保您的代码风格保持干净和一致。

Pint会随所有新的Laravel应用程序自动安装，因此您可以立即开始使用它。默认情况下，Pint不需要任何配置，并且将按照Laravel固执己见的编码风格修复代码中的代码风格问题。

<a name="installation"></a>
## 安装

Pint包含在Laravel框架的最新版本中，因此通常不需要安装。然而，对于较旧的应用程序，您可以通过Composer安装Laravel Pint：

```shell
composer require laravel/pint --dev
```

<a name="running-pint"></a>
## 跑步Pint

您可以通过调用项目`vendor/bin`目录中可用的`pint`二进制文件来指示Pint修复代码样式问题：

```shell
./vendor/bin/pint
```

如果您希望Pint以并行模式运行（实验性）以提高性能，您可以使用`--parallel`选项：

```shell
./vendor/bin/pint --parallel
```

并行模式还允许您通过`--max-processes`选项指定运行的最大进程数。如果未提供此选项，Pint将使用您机器上的每个可用核心：

```shell
./vendor/bin/pint --parallel --max-processes=4
```

您也可以对特定文件或目录运行Pint：

```shell
./vendor/bin/pint app/Models

./vendor/bin/pint app/Models/User.php
```

默认情况下，Pint不格式化Blade模板。如果您也想格式化您的`.blade.php`文件，您可以使用`--blade`选项，该选项为当前运行启用[`Pint/laravel_blade`](#laravel-blade)规则，而无需修改您的`pint.json`文件：

```shell
./vendor/bin/pint --blade
```

Pint将显示其更新的所有文件的完整列表。您可以通过在调用Pint时提供`-v`选项来查看有关Pint更改的更多详细信息：

```shell
./vendor/bin/pint -v
```

如果您希望Pint简单地检查代码是否有样式错误而不实际更改文件，您可以使用`--test`选项。 Pint如果发现任何代码风格错误，将返回非零退出代码：

```shell
./vendor/bin/pint --test
```

如果你希望Pint只根据Git修改与提供的分支不同的文件，你可以使用`--diff=[branch]`选项。这可以在 CI 环境（如 GitHub 操作）中有效使用，通过仅检查新的或修改的文件来节省时间：

```shell
./vendor/bin/pint --diff=main
```

如果你希望Pint只修改Git中未提交更改的文件，可以使用`--dirty`选项：

```shell
./vendor/bin/pint --dirty
```

如果您希望Pint修复任何具有代码风格错误的文件，但如果修复了任何错误，也希望以非零退出代码退出，您可以使用`--repair`选项：

```shell
./vendor/bin/pint --repair
```

<a name="configuring-pint"></a>
## 配置Pint

如前所述，Pint不需要任何配置。但是，如果您希望自定义预设、规则或检查的文件夹，您可以通过在项目的根目录中创建`pint.json`文件来实现：

```json
{
    "preset": "laravel"
}
```

另外，如果您希望使用特定目录中的`pint.json`，则可以在调用Pint时提供`--config`选项：

```shell
./vendor/bin/pint --config vendor/my-company/coding-style/pint.json
```

<a name="presets"></a>
### 预设

预设定义了一组可用于修复代码中的代码样式问题的规则。默认情况下，Pint使用`laravel`预设，它通过遵循Laravel固执己见的编码风格来修复问题。但是，您可以通过将`--preset`选项提供给Pint来指定不同的预设：

```shell
./vendor/bin/pint --preset psr12
```

如果您愿意，您也可以在项目的`pint.json`文件中设置预设：

```json
{
    "preset": "psr12"
}
```

Pint目前支持的预设有：`laravel`、`per`、`psr12`、`symfony`、`empty`。

<a name="rules"></a>
### 规则

规则是风格指南，Pint将使用它来修复代码中的代码风格问题。如上所述，预设是预定义的规则组，对于大多数PHP项目来说应该是完美的，因此您通常不需要担心它们包含的单个规则。

但是，如果您愿意，您可以在`pint.json`文件中启用或禁用特定规则，或使用`empty`预设并从头开始定义规则：

```json
{
    "preset": "laravel",
    "rules": {
        "simplified_null_return": true,
        "array_indentation": false,
        "new_with_parentheses": {
            "anonymous_class": true,
            "named_class": true
        }
    }
}
```

Pint建立在[PHP CS修复器](https://github.com/FriendsOfPHP/PHP-CS-Fixer)之上。因此，您可以使用它的任何规则来修复项目中的代码风格问题：[PHP CS 固定器配置器](https://mlocati.github.io/php-cs-fixer-configurator)。

<a name="custom-rules"></a>
#### 自定义规则

除了PHPCS Fixer规则外，Pint还提供前缀为`Pint/`的自定义规则。这些规则默认不启用，但您可以在`pint.json`文件中启用它们。

<a name="laravel-blade"></a>
##### `Pint/laravel_blade`

此规则格式化您的Blade模板，将一致的缩进、间距和属性格式应用于您的`.blade.php`文件。默认情况下，Pint不会格式化Blade文件，因此您必须在`pint.json`文件中启用此规则才能选择加入：

```json
{
    "preset": "laravel",
    "rules": {
        "Pint/laravel_blade": true
    }
}
```

启用后，每当运行时，Pint都会格式化您的Blade模板以及PHP文件：

```shell
./vendor/bin/pint
```

或者，如果您想在一次运行中启用此规则而不修改`pint.json`文件，您可以使用`--blade`选项：

```shell
./vendor/bin/pint --blade
```

在幕后，该规则使用[更漂亮](https://prettier.io)以及`prettier-plugin-blade`和`prettier-plugin-tailwindcss`插件，因此[Node.js](https://nodejs.org)必须安装在您的计算机上。首次运行Pint并启用此规则时，Pint将检测任何缺失的 Prettier 依赖项并提示您安装它们。

> [!NOTE]
> 此规则自动跳过通常依赖于其自身格式的文件，例如位于`resources/views/emails`和`resources/views/mail`目录中的[Laravel 提升](https://github.com/laravel/boost)指南和电子邮件视图。

<a name="phpdoc-type-annotations-only"></a>
##### `Pint/phpdoc_type_annotations_only`

此规则从代码中删除所有注释和文档块散文，仅保留包含`@`注释的行，例如`@param`，`@return`，`@var`，`@phpstan-type`等：

```php
/**
 * Get the posts for the user. [tl! remove]
 * [tl! remove]
 * @return HasMany<Post, $this>
 */
public function posts(): HasMany
```

没有`@`注释的单行注释和块注释被完全删除。如果您想保留特定评论，可以在其前面加上`@note`、`@warning`或`@todo`：

```php
// @note This comment will be preserved.
```

要启用此规则，请将其添加到您的`pint.json`文件中：

```json
{
    "preset": "laravel",
    "rules": {
        "Pint/phpdoc_type_annotations_only": true
    }
}
```

> [!NOTE]
> 该规则会自动跳过`config`目录中的文件，因为配置文件通常依赖于文档注释。

<a name="excluding-files-or-folders"></a>
### 排除文件/文件夹

默认情况下，Pint将检查项目中除`vendor`目录中的所有`.php`个文件。如果您想排除更多文件夹，可以使用`exclude`配置选项来实现：

```json
{
    "exclude": [
        "my-specific/folder"
    ]
}
```

如果您希望排除所有包含给定名称模式的文件，您可以使用`notName`配置选项来执行此操作：

```json
{
    "notName": [
        "*-my-file.php"
    ]
}
```

如果您想通过提供文件的确切路径来排除文件，您可以使用`notPath`配置选项来执行此操作：

```json
{
    "notPath": [
        "path/to/excluded-file.php"
    ]
}
```

<a name="continuous-integration"></a>
## 持续集成

<a name="running-tests-on-github-actions"></a>
### GitHub 操作

要使用Laravel Pint自动检查您的项目，您可以将[GitHub 操作](https://github.com/features/actions)配置为在新代码推送到 GitHub 时运行Pint。首先，请确保在 **设置 > 操作 > 常规 > 工作流权限** 中向 GitHub 内的工作流授予“读写权限”。然后，创建`.github/workflows/lint.yml`文件，内容如下：

```yaml
name: Fix Code Style

on: [push]

jobs:
  lint:
    runs-on: ubuntu-latest
    strategy:
      fail-fast: true
      matrix:
        php: [8.4]

    steps:
      - name: Checkout code
        uses: actions/checkout@v5

      - name: Setup PHP
        uses: shivammathur/setup-php@v2
        with:
          php-version: ${{ matrix.php }}
          tools: pint

      - name: Run Pint
        run: pint

      - name: Commit linted files
        uses: stefanzweifel/git-auto-commit-action@v6
```
