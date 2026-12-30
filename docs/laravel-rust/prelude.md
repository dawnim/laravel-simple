# 预导入模块（Prelude）

- [简介](#introduction)
- [预导入模块包含的内容](#what-the-prelude-includes)
- [导入其他所有内容](#importing-everything-else)
- [测试预导入模块](#the-testing-prelude)

<a name="introduction"></a>
## 简介

应用的多数文件都会用到同一组 Laravel 类型，例如请求、响应、重定向、路由器和视图。可以在文件顶部导入 Laravel 的预导入模块，一次引入这些常用类型：

```rust
use laravel::prelude::*;

#[laravel::input]
pub struct Rename {
    name: Option<String>,
}

pub async fn store(request: Request) -> laravel::Result<Redirect> {
    let name = request.parse::<Rename>()?.name.or_abort(422)?;

    // ...

    Ok(Redirect::back())
}
```

文档中的大多数示例都假定已导入此模块。

<a name="what-the-prelude-includes"></a>
## 预导入模块包含的内容

预导入模块包括大多数处理函数和路由文件使用的类型：

- `Request`、`Response`、`Redirect`、`Json`、`Query`、`StatusCode`
- 路由使用的 `Router` 和 `Params`
- `Session`、`Inject`、`Application`
- 用于提取[已验证输入](validation.md#validation-quickstart)的 `Valid`，以及用于获取[当前登录用户](authentication.md#retrieving-the-logged-in-user)的 `Authenticated`
- 生成[路由 URL](urls.md#urls-for-routes) 的 `route!` 宏和执行[重定向](responses.md#redirecting-to-routes)的 `redirect!` 宏
- 渲染[视图](views.md)用到的 `view` 函数和 `data!` 宏
- `Enum` 和 `Newtype` 派生宏，用于将自定义枚举和单字段结构体用作[模型字段](models.md#enum-columns)和[表单字段](validation.md#enum-and-id-fields)

导入预导入模块也能为常用类型提供以下方法：

- 在结果上调用 `context` 和 `with_context` 来[添加错误上下文](errors.md#adding-context)
- 在可选值上调用 `or_abort`
- 用 `can` 和 `authorize` 进行[授权检查](authorization.md#checking-abilities)
- 用 `features` 查询[功能开关](feature-flags.md#checking-features)
- 用 `Rule::unique` 和 `Rule::exists` 构建[数据库验证规则](validation.md#database-records)
- `snake` 等[字符串辅助方法](strings.md)，以及 `is_past` 等[日期辅助方法](time.md)
- 用 `5.minutes()` 等表达式表示时长
- 在响应上调用 `with_cookie` 和 `without_cookie`
- 在模型列表上调用 `load`，或在关联上调用 `with`，实现[预加载](model-relationships.md#eager-loading)

这些方法由 trait 提供。文件需要导入预导入模块才能使用它们。如果编译器提示找不到 `or_abort` 等方法，请检查该文件的导入语句。

<a name="importing-everything-else"></a>
## 导入其他所有内容

从其自己的模块导入其他所有内容，例如`laravel::foundation::ServiceProvider`或`laravel::view::View`。这些文档每个部分中的第一个示例显示了其导入，并且后面的示例假定了它们。

预导入模块省略了 Laravel 的`Result`和`Error`类型，因此它们不会替换Rust自己的类型。将它们写为`laravel::Result`和`laravel::Error`，就像上面的处理函数一样。

<a name="the-testing-prelude"></a>
## 测试预导入模块

在您的测试中，改为导入测试预导入模块。它除了包含常规预导入模块的所有内容，以及测试应用程序所需的内容：

- `get`、`post`以及其他请求方式，向您的应用程序发送请求
- `command`，运行控制台命令
- `assert_database_has`和其他数据库断言
- `json!`宏，用于JSON请求体和断言

通过这一导入，测试可以发送请求并检查您的应用程序存储的内容：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn messages_can_be_posted(app: Application) {
    app.post("/messages")
        .json(json!({ "body": "Hello!" }))
        .await
        .assert_redirect();

    app.assert_database_has("messages", json!({ "body": "Hello!" })).await;
}
```

[测试指南](testing.md)介绍了测试客户端的用法，包括模拟已登录用户、检查数据库、模拟 HTTP 请求和调整测试时间。
