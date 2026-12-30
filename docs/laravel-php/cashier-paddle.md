# Cashier（Paddle）

- [简介](#introduction)
- [升级中Cashier](#upgrading-cashier)
- [安装](#installation)
    - [桨沙箱](#paddle-sandbox)
- [配置](#configuration)
    - [计费模型](#billable-model)
    - [API 密钥](#api-keys)
    - [桨JS](#paddle-js)
    - [货币配置](#currency-configuration)
    - [覆盖默认模型](#overriding-default-models)
- [快速入门](#quickstart)
    - [销售产品](#quickstart-selling-products)
    - [销售订阅](#quickstart-selling-subscriptions)
- [结帐会话](#checkout-sessions)
    - [叠加结帐](#overlay-checkout)
    - [在线结账](#inline-checkout)
    - [宾客结账](#guest-checkouts)
- [价格预览](#price-previews)
    - [客户价格预览](#customer-price-previews)
    - [折扣](#price-discounts)
- [客户](#customers)
    - [客户默认值](#customer-defaults)
    - [检索客户](#retrieving-customers)
    - [创造客户](#creating-customers)
- [订阅](#subscriptions)
    - [创建订阅](#creating-subscriptions)
    - [检查订阅状态](#checking-subscription-status)
    - [订阅单次收费](#subscription-single-charges)
    - [更新付款信息](#updating-payment-information)
    - [改变计划](#changing-plans)
    - [认购数量](#subscription-quantity)
    - [多种产品的订阅](#subscriptions-with-multiple-products)
    - [多重订阅](#multiple-subscriptions)
    - [暂停订阅](#pausing-subscriptions)
    - [取消订阅](#canceling-subscriptions)
- [订阅试用](#subscription-trials)
    - [预先付款方式](#with-payment-method-up-front)
    - [没有预先付款方式](#without-payment-method-up-front)
    - [延长或激活试用](#extend-or-activate-a-trial)
- [处理 Paddle Webhooks](#handling-paddle-webhooks)
    - [定义 Webhook 事件处理函数](#defining-webhook-event-handlers)
    - [验证 Webhook 签名](#verifying-webhook-signatures)
- [单次收费](#single-charges)
    - [产品收费](#charging-for-products)
    - [退款事务](#refunding-transactions)
    - [贷记事务](#crediting-transactions)
- [事务](#transactions)
    - [过去和即将付款](#past-and-upcoming-payments)
- [测试](#testing)

<a name="introduction"></a>
## 简介

> [!WARNING]
> 本文档适用于CashierPaddle 2.x 与 Paddle Billing 的集成。如果您仍在使用 Paddle Classic，则应该使用[Cashier 桨1.x](https://github.com/laravel/cashier-paddle/tree/1.x)。

[Laravel Cashier 桨](https://github.com/laravel/cashier-paddle)为[桨的](https://paddle.com)订阅计费服务提供富有表现力、链式界面。它可以处理几乎所有您害怕的样板订阅计费代码。除了基本的订阅管理外，Cashier还可以处理：交换订阅、订阅“数量”、订阅暂停、取消宽限期等等。

在深入研究CashierPaddle 之前，我们建议您先回顾一下 Paddle 的[概念指南](https://developer.paddle.com/concepts/overview)和[API文档](https://developer.paddle.com/api-reference/overview)。

<a name="upgrading-cashier"></a>
## 升级中Cashier

当升级到新版本Cashier时，请务必仔细查看[升级指南](https://github.com/laravel/cashier-paddle/blob/master/UPGRADE.md)。

<a name="installation"></a>
## 安装

首先，使用Composer包管理器安装Paddle的Cashier包：

```shell
composer require laravel/cashier-paddle
```

接下来，您应该使用`vendor:publish` Artisan命令发布Cashier个迁移文件：

```shell
php artisan vendor:publish --tag="cashier-migrations"
```

然后，您应该运行应用程序的数据库迁移。 Cashier迁移将创建一个新的`customers`表。此外，将创建新的`subscriptions`和`subscription_items`表来存储所有客户的订阅。最后，将创建一个新的`transactions`表来存储与您的客户关联的所有 Paddle 事务：

```shell
php artisan migrate
```

> [!WARNING]
> 为了确保Cashier正确处理所有Paddle事件，请记住[设置Cashier的webhook处理](#handling-paddle-webhooks)。

<a name="paddle-sandbox"></a>
### 桨沙箱

在本地和分期开发期间，您应该[注册 Paddle 沙盒帐户](https://sandbox-login.paddle.com/signup)。该帐户将为您提供一个沙盒环境来测试和开发您的应用程序，而无需实际付款。您可以使用Paddle的[测试卡号码](https://developer.paddle.com/concepts/payment-methods/credit-debit-card#test-payment-method)来模拟各种支付场景。

使用 Paddle Sandbox 环境时，应将应用程序的`.env`文件中的`PADDLE_SANDBOX`环境变量设置为`true`：

```ini
PADDLE_SANDBOX=true
```

完成应用程序开发后，您可以[申请Paddle供应商账户](https://paddle.com)。在您的应用程序投入生产之前，Paddle 需要批准您的应用程序的域。

<a name="configuration"></a>
## 配置

<a name="billable-model"></a>
### 计费模型

在使用Cashier之前，您必须将`Billable`trait添加到您的用户模型定义中。此trait提供了各种方法来允许您执行常见的计费任务，例如创建订阅和更新付款方式信息：

```php
use Laravel\Paddle\Billable;

class User extends Authenticatable
{
    use Billable;
}
```

如果您的计费实体不是用户，您还可以将trait添加到这些类中：

```php
use Illuminate\Database\Eloquent\Model;
use Laravel\Paddle\Billable;

class Team extends Model
{
    use Billable;
}
```

<a name="api-keys"></a>
### API 密钥

接下来，您应该在应用程序的`.env`文件中配置您的 Paddle 键。您可以从 Paddle 控制面板检索 Paddle API 密钥：

```ini
PADDLE_CLIENT_SIDE_TOKEN=your-paddle-client-side-token
PADDLE_API_KEY=your-paddle-api-key
PADDLE_RETAIN_KEY=your-paddle-retain-key
PADDLE_WEBHOOK_SECRET="your-paddle-webhook-secret"
PADDLE_SANDBOX=true
```

当使用[Paddle 的沙箱环境](#paddle-sandbox)时，`PADDLE_SANDBOX`环境变量应设置为`true`。如果您将应用程序部署到生产环境并使用 Paddle 的实时供应商环境，则`PADDLE_SANDBOX`变量应设置为`false`。

`PADDLE_RETAIN_KEY`是可选的，仅当您使用带有[保留](https://developer.paddle.com/concepts/retain/overview)的Paddle时才应设置。

<a name="paddle-js"></a>
### 桨JS

Paddle 依靠自己的 JavaScript 库来启动 Paddle 结帐小部件。您可以通过将`@paddleJS` Blade指令放置在应用程序布局的结束`</head>`标记之前来加载JavaScript库：

```blade
<head>
    ...

    @paddleJS
</head>
```

<a name="currency-configuration"></a>
### 货币配置

您可以指定在格式化货币值以在发票上显示时要使用的区域设置。在内部，Cashier利用[PHP的`NumberFormatter`班级](https://www.php.net/manual/en/class.numberformatter.php)来设置货币区域：

```ini
CASHIER_CURRENCY_LOCALE=nl_BE
```

> [!WARNING]
> 为了使用除`en`以外的区域设置，请确保在您的服务器上安装并配置了`ext-intl` PHP扩展。

<a name="overriding-default-models"></a>
### 覆盖默认模型

您可以自由地扩展Cashier内部使用的模型，通过定义自己的模型并扩展相应的Cashier模型：

```php
use Laravel\Paddle\Subscription as CashierSubscription;

class Subscription extends CashierSubscription
{
    // ...
}
```

定义模型后，您可以通过`Laravel\Paddle\Cashier`类指示Cashier使用您的自定义模型。通常，您应该在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中告知Cashier您的自定义模型：

```php
use App\Models\Cashier\Subscription;
use App\Models\Cashier\Transaction;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Cashier::useSubscriptionModel(Subscription::class);
    Cashier::useTransactionModel(Transaction::class);
}
```

<a name="quickstart"></a>
## 快速入门

<a name="quickstart-selling-products"></a>
### 销售产品

> [!NOTE]
> 在使用 Paddle Checkout 之前，您应该在 Paddle 仪表板中定义具有固定价格的产品。另外，您应该[配置 Paddle 的 webhook 处理](#handling-paddle-webhooks)。

通过应用程序提供产品和订阅计费可能会令人生畏。然而，借助Cashier和[Paddle 的结帐叠加层](https://developer.paddle.com/concepts/sell/overlay-checkout)，您可以轻松构建现代、强大的支付集成。

为了向客户收取非经常性、单次收费产品的费用，我们将利用Cashier通过 Paddle 的 Checkout Overlay 向客户收取费用，客户将在其中提供付款详细信息并确认购买。通过 Checkout Overlay 完成付款后，客户将被重定向到您在应用程序中选择的成功 URL：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $request->user()->checkout('pri_deluxe_album')
        ->returnTo(route('dashboard'));

    return view('buy', ['checkout' => $checkout]);
})->name('checkout');
```

正如您在上面的示例中所看到的，我们将利用Cashier提供的`checkout`方法来创建结帐对象，以向客户呈现给定“价格标识符”的 Paddle Checkout Overlay。使用Paddle时，“价格”参见[特定产品的规定价格](https://developer.paddle.com/build/products/create-products-prices)。

如果有必要，`checkout`方法会自动在 Paddle 中创建一个客户，并将该 Paddle 客户记录连接到您应用程序数据库中相应的用户。完成结帐会话后，客户将被重定向到专用的成功页面，您可以在其中向客户显示信息性消息。

在`buy`视图中，我们将包含一个按钮来显示结帐叠加层。 `paddle-button` Blade组件包含在Cashier桨中；不过，您也可以[手动渲染覆盖结账](#manually-rendering-an-overlay-checkout)：

```html
<x-paddle-button :checkout="$checkout" class="px-8 py-4">
    Buy Product
</x-paddle-button>
```

<a name="providing-meta-data-to-paddle-checkout"></a>
#### 向 Paddle Checkout 提供元数据

销售产品时，通常通过您自己的应用程序定义的`Cart`和`Order`模型来跟踪已完成的订单和购买的产品。将客户重定向到 Paddle 的 Checkout Overlay 来完成购买时，您可能需要提供现有订单标识符，以便在客户重定向回您的应用程序时，您可以将已完成的购买与相应的订单关联起来。

为此，您可以向`checkout`方法提供一组自定义数据。让我们想象一下，当用户开始结账过程时，我们的应用程序中会创建一个待处理的`Order`。请记住，本例中的`Cart`和`Order`模型只是说明性的，并非由Cashier提供。您可以根据自己的应用程序的需求自由实现这些概念：

```php
use App\Models\Cart;
use App\Models\Order;
use Illuminate\Http\Request;

Route::get('/cart/{cart}/checkout', function (Request $request, Cart $cart) {
    $order = Order::create([
        'cart_id' => $cart->id,
        'price_ids' => $cart->price_ids,
        'status' => 'incomplete',
    ]);

    $checkout = $request->user()->checkout($order->price_ids)
        ->customData(['order_id' => $order->id]);

    return view('billing', ['checkout' => $checkout]);
})->name('checkout');
```

正如您在上面的示例中所看到的，当用户开始结帐流程时，我们将向`checkout`方法提供所有购物车/订单的关联 Paddle 价格标识符。当然，您的应用程序负责将这些商品与“购物车”或客户添加的订单相关联。我们还通过`customData`方法向 Paddle Checkout Overlay 提供订单 ID。

当然，一旦客户完成结帐流程，您可能希望将订单标记为“完成”。为此，您可以监听由 Paddle 调度并通过Cashier事件引发的 webhook，将订单信息存储在您的数据库中。

首先，监听Cashier派发的`TransactionCompleted`事件。通常，您应该在应用程序的`AppServiceProvider`的`boot`方法中注册事件监听器：

```php
use App\Listeners\CompleteOrder;
use Illuminate\Support\Facades\Event;
use Laravel\Paddle\Events\TransactionCompleted;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(TransactionCompleted::class, CompleteOrder::class);
}
```

在此示例中，`CompleteOrder`监听器可能如下所示：

```php
namespace App\Listeners;

use App\Models\Order;
use Laravel\Paddle\Cashier;
use Laravel\Paddle\Events\TransactionCompleted;

class CompleteOrder
{
    /**
     * Handle the incoming Cashier webhook event.
     */
    public function handle(TransactionCompleted $event): void
    {
        $orderId = $event->payload['data']['custom_data']['order_id'] ?? null;

        $order = Order::findOrFail($orderId);

        $order->update(['status' => 'completed']);
    }
}
```

关于[`transaction.completed`事件包含的数据](https://developer.paddle.com/webhooks/transactions/transaction-completed)的更多信息请参考Paddle的文档。

<a name="quickstart-selling-subscriptions"></a>
### 销售订阅

> [!NOTE]
> 在使用 Paddle Checkout 之前，您应该在 Paddle 仪表板中定义具有固定价格的产品。另外，您应该[配置 Paddle 的 webhook 处理](#handling-paddle-webhooks)。

通过应用程序提供产品和订阅计费可能会令人生畏。然而，借助Cashier和[Paddle 的结帐叠加层](https://developer.paddle.com/concepts/sell/overlay-checkout)，您可以轻松构建现代、强大的支付集成。

要了解如何使用Cashier和 Paddle 的 Checkout Overlay 来销售订阅，让我们考虑具有基本月度 (`price_basic_monthly`) 和年度 (`price_basic_yearly`) 计划的订阅服务的简单场景。这两个价格可以在我们的 Paddle 仪表板中分组在“基本”产品 (`pro_basic`) 下。此外，我们的订阅服务可能会提供“专家”计划，如`pro_expert`。

首先，让我们了解客户如何订阅我们的服务。当然，您可以想象客户可能会在我们的应用程序定价页面上单击基本计划的“订阅”按钮。此按钮将为他们选择的计划调用 Paddle Checkout Overlay。首先，我们通过`checkout`方法发起一个结帐会话：

```php
use Illuminate\Http\Request;

Route::get('/subscribe', function (Request $request) {
    $checkout = $request->user()->checkout('price_basic_monthly')
        ->returnTo(route('dashboard'));

    return view('subscribe', ['checkout' => $checkout]);
})->name('subscribe');
```

在`subscribe`视图中，我们将包含一个按钮来显示结帐叠加层。 `paddle-button` Blade组件包含在Cashier桨中；不过，您也可以[手动渲染覆盖结账](#manually-rendering-an-overlay-checkout)：

```html
<x-paddle-button :checkout="$checkout" class="px-8 py-4">
    Subscribe
</x-paddle-button>
```

现在，当单击“订阅”按钮时，客户将能够输入其付款详细信息并启动订阅。要了解他们的订阅何时真正开始（因为某些付款方式需要几秒钟的处理时间），您还应该[配置Cashier的webhook处理](#handling-paddle-webhooks)。

现在客户可以开始订阅，我们需要限制应用程序的某些部分，以便只有订阅的用户才能访问它们。当然，我们总是可以通过Cashier的`Billable`trait提供的`subscribed`方法来确定用户当前的订阅状态：

```blade
@if ($user->subscribed())
    <p>You are subscribed.</p>
@endif
```

我们甚至可以轻松确定用户是否订阅了特定产品或价格：

```blade
@if ($user->subscribedToProduct('pro_basic'))
    <p>You are subscribed to our Basic product.</p>
@endif

@if ($user->subscribedToPrice('price_basic_monthly'))
    <p>You are subscribed to our monthly Basic plan.</p>
@endif
```

<a name="quickstart-building-a-subscribed-middleware"></a>
#### 构建订阅中间件

为了方便起见，您可能希望创建一个[中间件](/docs/{{version}}/middleware)来确定传入的请求是否来自订阅用户。一旦定义了这个中间件，您可以轻松地将其分配给一个路由，以防止未订阅的用户访问该路由：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class Subscribed
{
    /**
     * Handle an incoming request.
     */
    public function handle(Request $request, Closure $next): Response
    {
        if (! $request->user()?->subscribed()) {
            // Redirect user to billing page and ask them to subscribe...
            return redirect('/subscribe');
        }

        return $next($request);
    }
}
```

定义中间件后，您可以将其分配给路由：

```php
use App\Http\Middleware\Subscribed;

Route::get('/dashboard', function () {
    // ...
})->middleware([Subscribed::class]);
```

<a name="quickstart-allowing-customers-to-manage-their-billing-plan"></a>
#### 允许客户管理他们的计费计划

当然，客户可能希望将其订阅计划更改为其他产品或“级别”。在上面的示例中，我们希望允许客户将其计划从按月订阅更改为按年订阅。为此，您需要实现类似按钮之类的东西，该按钮会引导至以下路由：

```php
use Illuminate\Http\Request;

Route::put('/subscription/{price}/swap', function (Request $request, $price) {
    $user->subscription()->swap($price); // With "$price" being "price_basic_yearly" for this example.

    return redirect()->route('dashboard');
})->name('subscription.swap');
```

除了交换计划之外，您还需要允许客户取消订阅。与交换计划一样，提供一个通往以下路由的按钮：

```php
use Illuminate\Http\Request;

Route::put('/subscription/cancel', function (Request $request, $price) {
    $user->subscription()->cancel();

    return redirect()->route('dashboard');
})->name('subscription.cancel');
```

现在，您的订阅将在计费周期结束时取消。

> [!NOTE]
> 只要您配置了Cashier的 webhook 处理，Cashier就会通过检查从 Paddle 传入的 webhook，自动保持应用程序的Cashier相关数据库表同步。因此，例如，当您通过 Paddle 的仪表板取消客户的订阅时，Cashier将收到相应的 webhook 并在应用程序的数据库中将订阅标记为“已取消”。

<a name="checkout-sessions"></a>
## 结帐会话

大多数向客户计费的操作都是通过 Paddle 的[结账叠加小部件](https://developer.paddle.com/build/checkout/build-overlay-checkout)或利用[在线结账](https://developer.paddle.com/build/checkout/build-branded-inline-checkout)进行“结账”。

在使用 Paddle 处理结帐付款之前，您应该在 Paddle 结帐设置仪表板中定义应用程序的[默认付款链接](https://developer.paddle.com/build/transactions/default-payment-link#set-default-link)。

<a name="overlay-checkout"></a>
### 叠加结帐

在显示结帐叠加窗口小部件之前，您必须使用Cashier生成结帐会话。结帐会话将通知结帐小部件应执行的计费操作：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $user->checkout('pri_34567')
        ->returnTo(route('dashboard'));

    return view('billing', ['checkout' => $checkout]);
});
```

Cashier包含`paddle-button` [Blade组件](/docs/{{version}}/blade#components)。您可以将结账会话作为“prop”传递给该组件。然后，当单击此按钮时，将显示 Paddle 的结帐小部件：

```html
<x-paddle-button :checkout="$checkout" class="px-8 py-4">
    Subscribe
</x-paddle-button>
```

默认情况下，这将使用 Paddle 的默认样式显示小部件。您可以通过向组件添加[桨支持的属性](https://developer.paddle.com/paddlejs/html-data-attributes)和`data-theme='light'`属性一样来自定义小部件：

```html
<x-paddle-button :checkout="$checkout" class="px-8 py-4" data-theme="light">
    Subscribe
</x-paddle-button>
```

Paddle 结帐小部件是异步的。用户在小部件中创建订阅后，Paddle 将向您的应用程序发送一个 Webhook，以便您可以正确更新应用程序数据库中的订阅状态。因此，正确地[设置网络钩子](#handling-paddle-webhooks)来适应 Paddle 的状态变化非常重要。

> [!WARNING]
> 订阅状态更改后，接收相应 Webhook 的延迟通常很小，但您应该在应用程序中考虑到这一点，因为您的用户的订阅在完成结账后可能不会立即可用。

<a name="manually-rendering-an-overlay-checkout"></a>
#### 手动渲染叠加结账

您也可以不使用Laravel内置的Blade组件，手动渲染叠加结账。首先，生成结账会话[如前面的示例所示](#overlay-checkout)：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $user->checkout('pri_34567')
        ->returnTo(route('dashboard'));

    return view('billing', ['checkout' => $checkout]);
});
```

接下来，您可以使用Paddle.js来初始化结帐。在此示例中，我们将创建一个分配有`paddle_button`类的链接。 Paddle.js 将检测此类并在单击链接时显示覆盖结帐：

```blade
<?php
$items = $checkout->getItems();
$customer = $checkout->getCustomer();
$custom = $checkout->getCustomData();
?>

<a
    href='#!'
    class='paddle_button'
    data-items='{!! json_encode($items) !!}'
    @if ($customer) data-customer-id='{{ $customer->paddle_id }}' @endif
    @if ($custom) data-custom-data='{{ json_encode($custom) }}' @endif
    @if ($returnUrl = $checkout->getReturnUrl()) data-success-url='{{ $returnUrl }}' @endif
>
    Buy Product
</a>
```

<a name="inline-checkout"></a>
### 在线结账

如果您不想使用 Paddle 的“覆盖”样式结账小部件，Paddle 还提供了内联显示小部件的选项。虽然此方法不允许您调整任何结帐的 HTML 字段，但它允许您将小部件嵌入到应用程序中。

为了让您轻松开始内联结帐，Cashier包含`paddle-checkout` Blade组件。首先，您应该[生成结帐会话](#overlay-checkout)：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $user->checkout('pri_34567')
        ->returnTo(route('dashboard'));

    return view('billing', ['checkout' => $checkout]);
});
```

然后，您可以将结账会话传递给组件的`checkout`属性：

```blade
<x-paddle-checkout :checkout="$checkout" class="w-full" />
```

要调整内联结帐组件的高度，可以将`height`属性传递给Blade组件：

```blade
<x-paddle-checkout :checkout="$checkout" class="w-full" height="500" />
```

有关内联结账定制选项的更多详细信息，请咨询 Paddle 的[在线结账指南](https://developer.paddle.com/build/checkout/build-branded-inline-checkout)和[可用的结帐设置](https://developer.paddle.com/build/checkout/set-up-checkout-default-settings)。

<a name="manually-rendering-an-inline-checkout"></a>
#### 手动渲染内联结帐

您也可以在不使用Laravel内置Blade组件的情况下手动渲染内联结账。首先，生成结账会话[如前面的示例所示](#inline-checkout)：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $user->checkout('pri_34567')
        ->returnTo(route('dashboard'));

    return view('billing', ['checkout' => $checkout]);
});
```

接下来，您可以使用Paddle.js来初始化结帐。在这个例子中，我们将使用[Alpine.js](https://github.com/alpinejs/alpine)来演示这一点；但是，您可以根据自己的前端堆栈自由修改此示例：

```blade
<?php
$options = $checkout->options();

$options['settings']['frameTarget'] = 'paddle-checkout';
$options['settings']['frameInitialHeight'] = 366;
?>

<div class="paddle-checkout" x-data="{}" x-init="
    Paddle.Checkout.open(@json($options));
">
</div>
```

<a name="guest-checkouts"></a>
### 宾客结账

有时，您可能需要为不需要您的应用程序帐户的用户创建结账会话。为此，您可以使用`guest`方法：

```php
use Illuminate\Http\Request;
use Laravel\Paddle\Checkout;

Route::get('/buy', function (Request $request) {
    $checkout = Checkout::guest(['pri_34567'])
        ->returnTo(route('home'));

    return view('billing', ['checkout' => $checkout]);
});
```

然后，您可以向[桨按钮](#overlay-checkout)或[在线结账](#inline-checkout) Blade组件提供结帐会话。

<a name="price-previews"></a>
## 价格预览

Paddle 允许您自定义每种货币的价格，本质上是允许您为不同的国家/地区配置不同的价格。 CashierPaddle允许您使用`previewPrices`方法检索所有这些价格。此方法接受您希望检索价格的价格 ID：

```php
use Laravel\Paddle\Cashier;

$prices = Cashier::previewPrices(['pri_123', 'pri_456']);
```

币种将根据请求的IP地址确定；但是，您可以选择提供特定国家/地区来检索以下产品的价格：

```php
use Laravel\Paddle\Cashier;

$prices = Cashier::previewPrices(['pri_123', 'pri_456'], ['address' => [
    'country_code' => 'BE',
    'postal_code' => '1234',
]]);
```

检索价格后，您可以按照您的意愿显示它们：

```blade
<ul>
    @foreach ($prices as $price)
        <li>{{ $price->product['name'] }} - {{ $price->total() }}</li>
    @endforeach
</ul>
```

您还可以分别显示小计价格和税额：

```blade
<ul>
    @foreach ($prices as $price)
        <li>{{ $price->product['name'] }} - {{ $price->subtotal() }} (+ {{ $price->tax() }} tax)</li>
    @endforeach
</ul>
```

欲了解更多信息，[查看 Paddle 的 API 文档，了解价格预览](https://developer.paddle.com/api-reference/pricing-preview/preview-prices)。

<a name="customer-price-previews"></a>
### 客户价格预览

如果用户已经是客户，并且您想要显示适用于该客户的价格，您可以通过直接从客户实例检索价格来实现：

```php
use App\Models\User;

$prices = User::find(1)->previewPrices(['pri_123', 'pri_456']);
```

在内部，Cashier将使用用户的客户 ID 来检索以其货币表示的价格。例如，居住在美国的用户将看到美元价格，而比利时用户将看到欧元价格。如果找不到匹配的货币，将使用产品的默认货币。您可以在 Paddle 控制面板中自定义产品或订阅计划的所有价格。

<a name="price-discounts"></a>
### 折扣

您还可以选择显示折扣后的价格。调用`previewPrices`方法时，您通过`discount_id`选项提供折扣ID：

```php
use Laravel\Paddle\Cashier;

$prices = Cashier::previewPrices(['pri_123', 'pri_456'], [
    'discount_id' => 'dsc_123'
]);
```

然后，显示计算出的价格：

```blade
<ul>
    @foreach ($prices as $price)
        <li>{{ $price->product['name'] }} - {{ $price->total() }}</li>
    @endforeach
</ul>
```

<a name="customers"></a>
## 客户

<a name="customer-defaults"></a>
### 客户默认值

Cashier允许您在创建结帐会话时为客户定义一些有用的默认值。设置这些默认值允许您预先填写客户的电子邮件地址和姓名，以便他们可以立即转到结账小部件的付款部分。您可以通过覆盖计费模型上的以下方法来设置这些默认值：

```php
/**
 * Get the customer's name to associate with Paddle.
 */
public function paddleName(): string|null
{
    return $this->name;
}

/**
 * Get the customer's email address to associate with Paddle.
 */
public function paddleEmail(): string|null
{
    return $this->email;
}
```

这些默认值将用于Cashier中生成[结帐会话](#checkout-sessions)的每个操作。

<a name="retrieving-customers"></a>
### 检索客户

您可以使用`Cashier::findBillable`方法通过Paddle客户ID检索客户。此方法将返回计费模型的实例：

```php
use Laravel\Paddle\Cashier;

$user = Cashier::findBillable($customerId);
```

<a name="creating-customers"></a>
### 创造客户

有时，您可能希望在不开始订阅的情况下创建 Paddle 客户。您可以使用`createAsCustomer`方法来完成此操作：

```php
$customer = $user->createAsCustomer();
```

返回`Laravel\Paddle\Customer`的实例。在 Paddle 中创建客户后，您可以稍后开始订阅。您可以提供可选的`$options`数组来传入任何附加的[Paddle API 支持的客户创建参数](https://developer.paddle.com/api-reference/customers/create-customer)：

```php
$customer = $user->createAsCustomer($options);
```

<a name="subscriptions"></a>
## 订阅

<a name="creating-subscriptions"></a>
### 创建订阅

要创建订阅，首先从数据库中检索计费模型的实例，该实例通常是`App\Models\User`的实例。检索到模型实例后，您可以使用`subscribe`方法创建模型的结帐会话：

```php
use Illuminate\Http\Request;

Route::get('/user/subscribe', function (Request $request) {
    $checkout = $request->user()->subscribe($premium = 'pri_123', 'default')
        ->returnTo(route('home'));

    return view('billing', ['checkout' => $checkout]);
});
```

赋予`subscribe`方法的第一个参数是用户订阅的具体价格。该值应与 Paddle 中的价格标识符相对应。 `returnTo`方法接受一个 URL，您的用户在成功完成结帐后将被重定向到该 URL。传递给`subscribe`方法的第二个参数应该是订阅的内部“类型”。如果您的应用程序仅提供单一订阅，您可以将此称为`default`或`primary`。此订阅类型仅供内部应用程序使用，并不向用户显示。此外，它不应包含空格，并且在创建订阅后不应更改。

您还可以使用`customData`方法提供一系列有关订阅的自定义元数据：

```php
$checkout = $request->user()->subscribe($premium = 'pri_123', 'default')
    ->customData(['key' => 'value'])
    ->returnTo(route('home'));
```

创建订阅结帐会话后，可以将结帐会话提供给CashierPaddle 附带的`paddle-button` [Blade组件](#overlay-checkout)：

```blade
<x-paddle-button :checkout="$checkout" class="px-8 py-4">
    Subscribe
</x-paddle-button>
```

用户完成结帐后，Paddle 会调度`subscription_created` webhook。 Cashier将收到此网络钩子并为您的客户设置订阅。为了确保您的应用程序正确接收和处理所有 Webhook，请确保您拥有正确的[设置 webhook 处理](#handling-paddle-webhooks)。

<a name="checking-subscription-status"></a>
### 检查订阅状态

用户订阅您的应用程序后，您可以使用各种方便的方法检查他们的订阅状态。首先，如果用户有有效订阅，则`subscribed`方法返回`true`，即使该订阅当前处于试用期内：

```php
if ($user->subscribed()) {
    // ...
}
```

如果您的应用提供了多个订阅，您可以在调用`subscribed`方法时指定订阅：

```php
if ($user->subscribed('default')) {
    // ...
}
```

`subscribed`方法也是[路由中间件](/docs/{{version}}/middleware)的一个很好的候选者，允许您根据用户的订阅状态过滤对路由和控制器的访问：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class EnsureUserIsSubscribed
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        if ($request->user() && ! $request->user()->subscribed()) {
            // This user is not a paying customer...
            return redirect('/billing');
        }

        return $next($request);
    }
}
```

如果您想判断用户是否仍在试用期内，可以使用`onTrial`方法。此方法可用于确定是否应向用户显示警告，表明他们仍处于试用期：

```php
if ($user->subscription()->onTrial()) {
    // ...
}
```

`subscribedToPrice`方法可用于根据给定的Paddle价格ID确定用户是否订阅给定的计划。本例中我们将判断用户的`default`订阅是否为按月价主动订阅：

```php
if ($user->subscribedToPrice($monthly = 'pri_123', 'default')) {
    // ...
}
```

`recurring`方法可用于确定用户当前是否处于有效订阅状态，并且不再处于试用期或宽限期内：

```php
if ($user->subscription()->recurring()) {
    // ...
}
```

<a name="canceled-subscription-status"></a>
#### 取消订阅状态

判断用户是否曾经是活跃订阅者但已经取消订阅，可以使用`canceled`方法：

```php
if ($user->subscription()->canceled()) {
    // ...
}
```

您还可以确定用户是否已取消订阅，但仍处于“宽限期”，直到订阅完全到期。例如，如果用户在 3 月 5 日取消了原定于 3 月 10 日到期的订阅，则该用户将处于“宽限期”直至 3 月 10 日。另外，这段时间`subscribed`方法仍然会返回`true`：

```php
if ($user->subscription()->onGracePeriod()) {
    // ...
}
```

<a name="past-due-status"></a>
#### 逾期状态

如果订阅付款失败，则会标记为`past_due`。当您的订阅处于此状态时，在客户更新其付款信息之前，它不会处于活动状态。您可以在订阅实例上使用`pastDue`方法判断订阅是否过期：

```php
if ($user->subscription()->pastDue()) {
    // ...
}
```

当订阅逾期时，您应指示用户[更新他们的付款信息](#updating-payment-information)。

如果您希望订阅在`past_due`时仍被视为有效，您可以使用Cashier提供的`keepPastDueSubscriptionsActive`方法。通常，这个方法应该在你的`AppServiceProvider`的`register`方法中调用：

```php
use Laravel\Paddle\Cashier;

/**
 * Register any application services.
 */
public function register(): void
{
    Cashier::keepPastDueSubscriptionsActive();
}
```

> [!WARNING]
> 当订阅处于`past_due`状态时，在更新付款信息之前无法更改。因此，当订阅处于`past_due`状态时，`swap`和`updateQuantity`方法会抛出异常。

<a name="subscription-scopes"></a>
#### 订阅范围

大多数订阅状态也可用作查询范围，以便您可以轻松地查询数据库以查找处于给定状态的订阅：

```php
// Get all valid subscriptions...
$subscriptions = Subscription::query()->valid()->get();

// Get all of the canceled subscriptions for a user...
$subscriptions = $user->subscriptions()->canceled()->get();
```

下面提供了可用范围的完整列表：

```php
Subscription::query()->valid();
Subscription::query()->onTrial();
Subscription::query()->expiredTrial();
Subscription::query()->notOnTrial();
Subscription::query()->active();
Subscription::query()->recurring();
Subscription::query()->pastDue();
Subscription::query()->paused();
Subscription::query()->notPaused();
Subscription::query()->onPausedGracePeriod();
Subscription::query()->notOnPausedGracePeriod();
Subscription::query()->canceled();
Subscription::query()->notCanceled();
Subscription::query()->onGracePeriod();
Subscription::query()->notOnGracePeriod();
```

<a name="subscription-single-charges"></a>
### 订阅单次收费

订阅单次收费允许您在订阅的基础上向订阅者收取一次性费用。调用`charge`方法时必须提供一个或多个价格ID：

```php
// Charge a single price...
$response = $user->subscription()->charge('pri_123');

// Charge multiple prices at once...
$response = $user->subscription()->charge(['pri_123', 'pri_456']);
```

`charge`方法实际上不会向客户收取费用，直到下一个订阅计费间隔为止。如果您想立即向客户计费，您可以使用`chargeAndInvoice`方法：

```php
$response = $user->subscription()->chargeAndInvoice('pri_123');
```

<a name="updating-payment-information"></a>
### 更新付款信息

Paddle 始终会保存每个订阅的付款方式。如果您想更新订阅的默认付款方式，您应该使用订阅模型上的`redirectToUpdatePaymentMethod`方法将您的客户重定向到 Paddle 的托管付款方式更新页面：

```php
use Illuminate\Http\Request;

Route::get('/update-payment-method', function (Request $request) {
    $user = $request->user();

    return $user->subscription()->redirectToUpdatePaymentMethod();
});
```

当用户完成信息更新后，Paddle 将调度`subscription_updated` webhook，并且订阅详细信息将在您的应用程序数据库中更新。

<a name="changing-plans"></a>
### 改变计划

用户订阅您的应用程序后，他们有时可能想要更改为新的订阅计划。要更新用户的订阅计划，您应该将 Paddle 价格的标识符传递给订阅的`swap`方法：

```php
use App\Models\User;

$user = User::find(1);

$user->subscription()->swap($premium = 'pri_456');
```

如果您想更换套餐并立即向用户开具发票，而不是等待下一个计费周期，您可以使用`swapAndInvoice`方法：

```php
$user = User::find(1);

$user->subscription()->swapAndInvoice($premium = 'pri_456');
```

<a name="prorations"></a>
#### 按比例分配

默认情况下，Paddle 在计划之间交换时按比例分配费用。 `noProrate`方法可用于更新订阅而不按比例分配费用：

```php
$user->subscription('default')->noProrate()->swap($premium = 'pri_456');
```

如果您想立即禁止按比例给客户开具发票，可以将`swapAndInvoice`方法与`noProrate`结合使用：

```php
$user->subscription('default')->noProrate()->swapAndInvoice($premium = 'pri_456');
```

或者，为了不向您的客户收取订阅变更费用，您可以使用`doNotBill`方法：

```php
$user->subscription('default')->doNotBill()->swap($premium = 'pri_456');
```

更多关于Paddle的分配策略，请咨询Paddle的[按比例分配文件](https://developer.paddle.com/concepts/subscriptions/proration)。

<a name="subscription-quantity"></a>
### 认购数量

有时订阅会受到“数量”的影响。例如，项目管理应用程序可能对每个项目每月收取 10 美元的费用。要轻松增加或减少您的订阅数量，请使用`incrementQuantity`和`decrementQuantity`方法：

```php
$user = User::find(1);

$user->subscription()->incrementQuantity();

// Add five to the subscription's current quantity...
$user->subscription()->incrementQuantity(5);

$user->subscription()->decrementQuantity();

// Subtract five from the subscription's current quantity...
$user->subscription()->decrementQuantity(5);
```

或者，您可以使用`updateQuantity`方法设置具体数量：

```php
$user->subscription()->updateQuantity(10);
```

`noProrate`方法可用于更新订阅数量而不按比例分配费用：

```php
$user->subscription()->noProrate()->updateQuantity(10);
```

<a name="quantities-for-subscription-with-multiple-products"></a>
#### 多种产品的订阅数量

如果你的订阅是[订阅多个产品](#subscriptions-with-multiple-products)，你应该将你想要增加或减少的数量的价格ID作为第二个参数传递给增量/减量方法：

```php
$user->subscription()->incrementQuantity(1, 'price_chat');
```

<a name="subscriptions-with-multiple-products"></a>
### 多种产品的订阅

[订阅多个产品](https://developer.paddle.com/build/subscriptions/add-remove-products-prices-addons)允许您将多个计费产品分配给单个订阅。例如，假设您正在构建一个客户服务“帮助台”应用程序，其基本订阅价格为每月 10 美元，但提供实时聊天附加产品，每月额外支付 15 美元。

创建订阅结帐会话时，您可以通过将价格数组作为第一个参数传递给`subscribe`方法来为给定订阅指定多个产品：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $checkout = $request->user()->subscribe([
        'price_monthly',
        'price_chat',
    ]);

    return view('billing', ['checkout' => $checkout]);
});
```

在上面的示例中，客户的`default`订阅将附加两个价格。两种价格均按各自的计费间隔收取。如有必要，您可以传递键/值对的关联数组来指示每个价格的特定数量：

```php
$user = User::find(1);

$checkout = $user->subscribe(['price_monthly', 'price_chat' => 5]);
```

如果您想为现有订阅添加另一个价格，您必须使用订阅的`swap`方法。当调用`swap`方法时，您还应该包括订阅的当前价格和数量：

```php
$user = User::find(1);

$user->subscription()->swap(['price_chat', 'price_original' => 2]);
```

上面的示例将添加新价格，但直到下一个计费周期才会向客户收取费用。如果您想立即向客户计费您可以使用`swapAndInvoice`方式：

```php
$user->subscription()->swapAndInvoice(['price_chat', 'price_original' => 2]);
```

您可以使用`swap`方法从订阅中删除价格，并省略您要删除的价格：

```php
$user->subscription()->swap(['price_original' => 2]);
```

> [!WARNING]
> 您不能删除订阅的最后价格。相反，您应该简单地取消订阅。

<a name="multiple-subscriptions"></a>
### 多重订阅

Paddle 允许您的客户同时拥有多个订阅。例如，您可能经营一家提供游泳订阅和举重订阅的健身房，并且每种订阅可能有不同的定价。当然，客户应该能够订阅其中一个或两个计划。

当您的应用程序创建订阅时，您可以将订阅的类型作为第二个参数提供给`subscribe`方法。该类型可以是表示用户正在启动的订阅类型的任何字符串：

```php
use Illuminate\Http\Request;

Route::post('/swimming/subscribe', function (Request $request) {
    $checkout = $request->user()->subscribe($swimmingMonthly = 'pri_123', 'swimming');

    return view('billing', ['checkout' => $checkout]);
});
```

在此示例中，我们为客户启动了每月的游泳订阅。但是，他们可能希望稍后更换为按年订阅。当调整客户的订阅时，我们可以简单地对`swimming`订阅的价格进行调换：

```php
$user->subscription('swimming')->swap($swimmingYearly = 'pri_456');
```

当然，您也可以完全取消订阅：

```php
$user->subscription('swimming')->cancel();
```

<a name="pausing-subscriptions"></a>
### 暂停订阅

要暂停订阅，请调用用户订阅的`pause`方法：

```php
$user->subscription()->pause();
```

当订阅暂停时，Cashier会自动设置数据库中的`paused_at`列。此列用于确定`paused`方法何时开始返回`true`。例如，如果客户在 3 月 1 日暂停订阅，但订阅直到 3 月 5 日才安排重复，则`paused`方法将继续返回`false`，直到 3 月 5 日。这是因为通常允许用户继续使用应用程序，直到其计费周期结束。

默认情况下，暂停发生在下一个计费间隔，以便客户可以使用他们支付的剩余时间段。如果您想立即暂停订阅，可以使用`pauseNow`方法：

```php
$user->subscription()->pauseNow();
```

使用`pauseUntil`方法，您可以暂停订阅直到特定时刻：

```php
$user->subscription()->pauseUntil(now()->plus(months: 1));
```

或者，您可以使用`pauseNowUntil`方法立即暂停订阅，直到给定的时间点：

```php
$user->subscription()->pauseNowUntil(now()->plus(months: 1));
```

您可以使用`onPausedGracePeriod`方法判断用户是否已暂停订阅但仍处于“宽限期”：

```php
if ($user->subscription()->onPausedGracePeriod()) {
    // ...
}
```

要恢复暂停的订阅，您可以调用订阅的`resume`方法：

```php
$user->subscription()->resume();
```

> [!WARNING]
> 订阅暂停时无法修改。如果您想切换到不同的计划或更新数量，您必须首先恢复订阅。

<a name="canceling-subscriptions"></a>
### 取消订阅

如需取消订阅，请调用用户订阅的`cancel`方法：

```php
$user->subscription()->cancel();
```

当取消订阅时，Cashier会自动设置到您的数据库中的`ends_at`列。此列用于确定`subscribed`方法何时开始返回`false`。例如，如果客户在 3 月 1 日取消订阅，但订阅预计要到 3 月 5 日才结束，则`subscribed`方法将继续返回`true`，直到 3 月 5 日。这样做是因为通常允许用户继续使用应用程序，直到其计费周期结束。

您可以使用`onGracePeriod`方法判断用户是否已取消订阅但仍处于“宽限期”：

```php
if ($user->subscription()->onGracePeriod()) {
    // ...
}
```

如果您想立即取消订阅，可以调用订阅的`cancelNow`方法：

```php
$user->subscription()->cancelNow();
```

要阻止宽限期内的订阅被取消，您可以调用`stopCancelation`方法：

```php
$user->subscription()->stopCancelation();
```

> [!WARNING]
> Paddle 的订阅取消后将无法恢复。如果您的客户希望恢复订阅，他们将必须创建新的订阅。

<a name="subscription-trials"></a>
## 订阅试用

<a name="with-payment-method-up-front"></a>
### 预先付款方式

如果您想向客户提供试用期，同时仍预先收集付款方式信息，则应在 Paddle 仪表板中根据客户订阅的价格设置试用时间。然后，正常启动结帐会话：

```php
use Illuminate\Http\Request;

Route::get('/user/subscribe', function (Request $request) {
    $checkout = $request->user()
        ->subscribe('pri_monthly')
        ->returnTo(route('home'));

    return view('billing', ['checkout' => $checkout]);
});
```

当您的应用程序收到`subscription_created`事件时，Cashier将在您的应用程序数据库中的订阅记录上设置试用期结束日期，并指示 Paddle 在该日期之后才开始向客户计费。

> [!WARNING]
> 如果客户的订阅未在试用结束日期之前取消，他们将在试用期满后立即付费，因此您应确保将试用结束日期通知您的用户。

您可以使用用户实例的`onTrial`方法来确定用户是否在试用期内：

```php
if ($user->onTrial()) {
    // ...
}
```

要判断现有试用是否已过期，您可以使用`hasExpiredTrial`方法：

```php
if ($user->hasExpiredTrial()) {
    // ...
}
```

要确定用户是否正在试用特定订阅类型，您可以将类型提供给`onTrial`或`hasExpiredTrial`方法：

```php
if ($user->onTrial('default')) {
    // ...
}

if ($user->hasExpiredTrial('default')) {
    // ...
}
```

<a name="without-payment-method-up-front"></a>
### 没有预先付款方式

如果您想提供试用期而不预先收集用户的付款方式信息，您可以将附加到您的用户的客户记录中的`trial_ends_at`栏设置为您想要的试用结束日期。这通常在用户注册期间完成：

```php
use App\Models\User;

$user = User::create([
    // ...
]);

$user->createAsCustomer([
    'trial_ends_at' => now()->plus(days: 10)
]);
```

Cashier将此类试用称为“通用试用”，因为它不附加到任何现有订阅。如果当前日期未超过`trial_ends_at`的值，`User`实例上的`onTrial`方法将返回`true`：

```php
if ($user->onTrial()) {
    // User is within their trial period...
}
```

一旦您准备好为用户创建实际订阅，您就可以像往常一样使用`subscribe`方法：

```php
use Illuminate\Http\Request;

Route::get('/user/subscribe', function (Request $request) {
    $checkout = $request->user()
        ->subscribe('pri_monthly')
        ->returnTo(route('home'));

    return view('billing', ['checkout' => $checkout]);
});
```

要检索用户的试用结束日期，可以使用`trialEndsAt`方法。如果用户正在试用，此方法将返回Carbon日期实例，如果没有试用，则返回`null`。如果您想获取除默认订阅之外的特定订阅的试用结束日期，您还可以传递可选的订阅类型参数：

```php
if ($user->onTrial('default')) {
    $trialEndsAt = $user->trialEndsAt();
}
```

如果您想具体了解用户处于“通用”试用期内并且尚未创建实际订阅，您可以使用`onGenericTrial`方法：

```php
if ($user->onGenericTrial()) {
    // User is within their "generic" trial period...
}
```

<a name="extend-or-activate-a-trial"></a>
### 延长或激活试用

您可以通过调用`extendTrial`方法并指定试用应结束的时间来延长订阅的现有试用期：

```php
$user->subscription()->extendTrial(now()->plus(days: 5));
```

或者，您可以通过调用订阅上的`activate`方法结束试用来立即激活订阅：

```php
$user->subscription()->activate();
```

<a name="handling-paddle-webhooks"></a>
## 处理 Paddle Webhooks

Paddle 可以通过 Webhook 向您的应用程序通知各种事件。默认情况下，指向Cashier的webhook控制器的路由是由Cashier服务提供商注册的。该控制器将处理所有传入的 Webhook 请求。

默认情况下，此控制器将自动处理取消订阅失败次数过多、订阅更新和付款方式更改；但是，我们很快就会发现，您可以扩展此控制器来处理您喜欢的任何 Paddle Webhook 事件。

为了确保您的应用程序可以处理 Paddle webhook，请务必[在 Paddle 控制面板中配置 webhook URL](https://vendors.paddle.com/notifications-v2)。默认情况下，Cashier的webhook控制器响应`/paddle/webhook`URL路径。您应在 Paddle 控制面板中启用的所有 Webhook 的完整列表如下：

- 客户更新
- 事务完成
- 事务已更新
- 订阅已创建
- 订阅已更新
- 订阅已暂停
- 订阅已取消

> [!WARNING]
> 确保使用Cashier附带的[Webhook 签名验证](/docs/{{version}}/cashier-paddle#verifying-webhook-signatures)中间件保护传入请求。

<a name="webhooks-csrf-protection"></a>
#### Webhooks 和CSRF保护

由于 Paddle webhook 需要绕过Laravel的[CSRF保护](/docs/{{version}}/csrf)，因此您应该确保Laravel不会尝试验证传入的 Paddle webhook 的CSRF令牌。为此，您应该在应用程序的`bootstrap/app.php`文件中将`paddle/*`从CSRF保护中排除：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->preventRequestForgery(except: [
        'paddle/*',
    ]);
})
```

<a name="webhooks-local-development"></a>
#### Webhooks 和本地开发

为了让 Paddle 能够在本地开发期间发送您的应用程序 Webhooks，您需要通过站点共享服务（例如[恩格罗克](https://ngrok.com/)或[暴露](https://expose.dev/docs/introduction)）公开您的应用程序。如果您使用[Laravel Sail](/docs/{{version}}/sail)在本地开发应用程序，则可以使用Sail的[站点共享命令](/docs/{{version}}/sail#sharing-your-site)。

<a name="defining-webhook-event-handlers"></a>
### 定义 Webhook 事件处理函数

Cashier自动处理失败收费和其他常见 Paddle webhook 的订阅取消。但是，如果您想要处理其他 Webhook 事件，您可以通过监听Cashier调度的以下事件来实现：

- `Laravel\Paddle\Events\WebhookReceived`
- `Laravel\Paddle\Events\WebhookHandled`

这两个事件都包含 Paddle Webhook 的完整负载。例如，如果您希望处理`transaction.billed`webhook，您可以注册一个[监听器](/docs/{{version}}/events#defining-listeners)来处理该事件：

```php
<?php

namespace App\Listeners;

use Laravel\Paddle\Events\WebhookReceived;

class PaddleEventListener
{
    /**
     * Handle received Paddle webhooks.
     */
    public function handle(WebhookReceived $event): void
    {
        if ($event->payload['event_type'] === 'transaction.billed') {
            // Handle the incoming event...
        }
    }
}
```

Cashier还发出专用于接收到的 webhook 类型的事件。除了 Paddle 的完整负载之外，它们还包含用于处理 Webhook 的相关模型，例如计费模型、订阅或收据：

<div class="content-list" markdown="1">

- `Laravel\Paddle\Events\CustomerUpdated`
- `Laravel\Paddle\Events\TransactionCompleted`
- `Laravel\Paddle\Events\TransactionUpdated`
- `Laravel\Paddle\Events\SubscriptionCreated`
- `Laravel\Paddle\Events\SubscriptionUpdated`
- `Laravel\Paddle\Events\SubscriptionPaused`
- `Laravel\Paddle\Events\SubscriptionCanceled`

</div>

您还可以通过在应用程序的`.env`文件中定义`CASHIER_WEBHOOK`环境变量来覆盖默认的内置 webhook 路由。该值应该是您的 webhook 路由的完整 URL，并且需要与 Paddle 控制面板中设置的 URL 匹配：

```ini
CASHIER_WEBHOOK=https://example.com/my-paddle-webhook-url
```

<a name="verifying-webhook-signatures"></a>
### 验证 Webhook 签名

为了保护您的网络钩子，您可以使用[Paddle 的 webhook 签名](https://developer.paddle.com/webhooks/signature-verification)。为了方便起见，Cashier自动包含一个中间件，用于验证传入的 Paddle webhook 请求是否有效。

要启用 webhook 验证，请确保在应用程序的`.env`文件中定义`PADDLE_WEBHOOK_SECRET`环境变量。可以从您的 Paddle 帐户仪表板检索 Webhook 密钥。

<a name="single-charges"></a>
## 单次收费

<a name="charging-for-products"></a>
### 产品收费

如果您想为客户发起产品购买，您可以在计费模型实例上使用`checkout`方法来生成购买的结账会话。 `checkout`方法接受一个或多个价格ID。如有必要，可以使用关联数组来提供正在购买的产品的数量：

```php
use Illuminate\Http\Request;

Route::get('/buy', function (Request $request) {
    $checkout = $request->user()->checkout(['pri_tshirt', 'pri_socks' => 5]);

    return view('buy', ['checkout' => $checkout]);
});
```

生成结帐会话后，可以使用Cashier提供的`paddle-button` [Blade组件](#overlay-checkout)让用户查看Paddle结帐小部件并完成购买：

```blade
<x-paddle-button :checkout="$checkout" class="px-8 py-4">
    Buy
</x-paddle-button>
```

结账会话有一个`customData`方法，允许您将任何您想要的自定义数据传递给底层事务创建。请参阅[桨文档](https://developer.paddle.com/build/transactions/custom-data)以了解有关传递自定义数据时可用的选项的更多信息：

```php
$checkout = $user->checkout('pri_tshirt')
    ->customData([
        'custom_option' => $value,
    ]);
```

<a name="refunding-transactions"></a>
### 退款事务

退款事务会将退款金额退还至客户购买时使用的付款方式。如果您需要对购买的 Paddle 进行退款，您可以在`Cashier\Paddle\Transaction`模型上使用`refund`方法。此方法接受原因作为第一个参数、一个或多个要退款的价格 ID，以及作为关联数组的可选金额。您可以使用`transactions`方法检索给定计费模型的事务。

例如，假设我们想要对价格`pri_123`和`pri_456`的特定事务进行退款。我们要全额退款`pri_123`，但只退`pri_456`两块钱：

```php
use App\Models\User;

$user = User::find(1);

$transaction = $user->transactions()->first();

$response = $transaction->refund('Accidental charge', [
    'pri_123', // Fully refund this price...
    'pri_456' => 200, // Only partially refund this price...
]);
```

上面的示例对事务中的特定行项目进行退款。如果您想退款整个事务，只需提供一个原因：

```php
$response = $transaction->refund('Accidental charge');
```

更多退款信息请咨询[Paddle 的退款文件](https://developer.paddle.com/build/transactions/create-transaction-adjustments)。

> [!WARNING]
> 退款必须在完全处理之前得到 Paddle 的批准。

<a name="crediting-transactions"></a>
### 贷记事务

就像退款一样，您也可以信用事务。贷记事务会将资金添加到客户的余额中，以便可用于将来的购买。积分事务只能针对手动收取的事务进行，而不能针对自动收取的事务（例如订阅）进行，因为 Paddle 会自动处理订阅积分：

```php
$transaction = $user->transactions()->first();

// Credit a specific line item fully...
$response = $transaction->credit('Compensation', 'pri_123');
```

欲了解更多信息，[请参阅 Paddle 的有关积分的文档](https://developer.paddle.com/build/transactions/create-transaction-adjustments)。

> [!WARNING]
> 积分只能用于手动收取的事务。自动收集的事务由 Paddle 自己记入贷方。

<a name="transactions"></a>
## 事务

您可以通过`transactions`属性轻松检索计费模型事务的数组：

```php
use App\Models\User;

$user = User::find(1);

$transactions = $user->transactions;
```

事务代表您对产品和购买的付款，并附有发票。只有已完成的事务才会存储在应用程序的数据库中。

当列出客户的事务时，您可以使用事务实例的方法来显示相关的付款信息。例如，您可能希望在表中列出每笔事务，以便用户轻松下载任何发票：

```html
<table>
    @foreach ($transactions as $transaction)
        <tr>
            <td>{{ $transaction->billed_at->toFormattedDateString() }}</td>
            <td>{{ $transaction->total() }}</td>
            <td>{{ $transaction->tax() }}</td>
            <td><a href="{{ route('download-invoice', $transaction->id) }}" target="_blank">Download</a></td>
        </tr>
    @endforeach
</table>
```

`download-invoice`路由可能如下所示：

```php
use Illuminate\Http\Request;
use Laravel\Paddle\Transaction;

Route::get('/download-invoice/{transaction}', function (Request $request, Transaction $transaction) {
    return $transaction->redirectToInvoicePdf();
})->name('download-invoice');
```

<a name="past-and-upcoming-payments"></a>
### 过去和即将付款

您可以使用`lastPayment`和`nextPayment`方法检索并显示客户过去或即将支付的定期订阅费用：

```php
use App\Models\User;

$user = User::find(1);

$subscription = $user->subscription();

$lastPayment = $subscription->lastPayment();
$nextPayment = $subscription->nextPayment();
```

这两个方法都会返回`Laravel\Paddle\Payment`的实例；然而，当事务尚未通过 webhooks 同步时，`lastPayment`将返回`null`，而当计费周期结束时（例如取消订阅时），`nextPayment`将返回`null`：

```blade
Next payment: {{ $nextPayment->amount() }} due on {{ $nextPayment->date()->format('d/m/Y') }}
```

<a name="testing"></a>
## 测试

在测试时，您应该手动测试您的计费流程，以确保您的集成按预期工作。

对于自动化测试，包括在 CI 环境中执行的测试，您可以使用[Laravel的HTTP客户端](/docs/{{version}}/http-client#testing)来模拟对 Paddle 的 HTTP 调用。虽然这不会测试 Paddle 的实际响应，但它确实提供了一种测试应用程序的方法，而无需实际调用 Paddle 的 API。
