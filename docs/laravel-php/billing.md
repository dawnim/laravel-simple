# Cashier（Stripe）

- [简介](#introduction)
- [升级中Cashier](#upgrading-cashier)
- [安装](#installation)
- [配置](#configuration)
    - [计费模型](#billable-model)
    - [API 密钥](#api-keys)
    - [货币配置](#currency-configuration)
    - [税务配置](#tax-configuration)
    - [日志](#logging)
    - [使用自定义模型](#using-custom-models)
- [快速入门](#quickstart)
    - [销售产品](#quickstart-selling-products)
    - [销售订阅](#quickstart-selling-subscriptions)
- [客户](#customers)
    - [检索客户](#retrieving-customers)
    - [创造客户](#creating-customers)
    - [更新客户](#updating-customers)
    - [余额](#balances)
    - [税号](#tax-ids)
    - [将客户数据与 Stripe 同步](#syncing-customer-data-with-stripe)
    - [计费门户](#billing-portal)
- [付款方式](#payment-methods)
    - [存储付款方式](#storing-payment-methods)
    - [检索付款方式](#retrieving-payment-methods)
    - [付款方式存在](#payment-method-presence)
    - [更新默认付款方式](#updating-the-default-payment-method)
    - [添加付款方式](#adding-payment-methods)
    - [删除付款方式](#deleting-payment-methods)
- [订阅](#subscriptions)
    - [创建订阅](#creating-subscriptions)
    - [检查订阅状态](#checking-subscription-status)
    - [价格变动](#changing-prices)
    - [认购数量](#subscription-quantity)
    - [多种产品的订阅](#subscriptions-with-multiple-products)
    - [多重订阅](#multiple-subscriptions)
    - [基于使用量的计费](#usage-based-billing)
    - [订阅税](#subscription-taxes)
    - [订阅锚定日期](#subscription-anchor-date)
    - [取消订阅](#cancelling-subscriptions)
    - [恢复订阅](#resuming-subscriptions)
- [订阅试用](#subscription-trials)
    - [预先付款方式](#with-payment-method-up-front)
    - [没有预先付款方式](#without-payment-method-up-front)
    - [延长试验](#extending-trials)
- [处理 Stripe Webhooks](#handling-stripe-webhooks)
    - [定义 Webhook 事件处理函数](#defining-webhook-event-handlers)
    - [验证 Webhook 签名](#verifying-webhook-signatures)
- [单次收费](#single-charges)
    - [简单充电](#simple-charge)
    - [按发票收费](#charge-with-invoice)
    - [创建付款意向](#creating-payment-intents)
    - [退款费用](#refunding-charges)
- [发票](#invoices)
    - [检索发票](#retrieving-invoices)
    - [即将开具的发票](#upcoming-invoices)
    - [预览订阅发票](#previewing-subscription-invoices)
    - [生成发票 PDF](#generating-invoice-pdfs)
- [结账](#checkout)
    - [产品结账](#product-checkouts)
    - [单次收费结账](#single-charge-checkouts)
    - [订阅结账](#subscription-checkouts)
    - [收集税号](#collecting-tax-ids)
    - [宾客结账](#guest-checkouts)
- [处理付款失败](#handling-failed-payments)
    - [确认付款](#confirming-payments)
- [强客户身份验证 (SCA)](#strong-customer-authentication)
    - [需要额外确认的付款](#payments-requiring-additional-confirmation)
    - [休会付款通知](#off-session-payment-notifications)
- [条纹SDK](#stripe-sdk)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[Laravel Cashier 条纹](https://github.com/laravel/cashier-stripe)为[条纹的](https://stripe.com)订阅计费服务提供富有表现力、链式界面。它可以处理几乎所有您害怕编写的样板订阅计费代码。除了基本的订阅管理之外，Cashier还可以处理优惠券、交换订阅、订阅“数量”、取消宽限期，甚至生成发票 PDF。

<a name="upgrading-cashier"></a>
## 升级中Cashier

当升级到新版本Cashier时，请务必仔细查看[升级指南](https://github.com/laravel/cashier-stripe/blob/16.x/UPGRADE.md)。

> [!WARNING]
> Cashier使用由您安装的`stripe/stripe-php`SDK版本固定的Stripe API版本。例如，`stripe/stripe-php`21.x 使用 Stripe API 版本`2026-08-26.dahlia`。由于 Stripe SDK 的新主要版本通常针对新的 Stripe API 版本，因此您应该在将`stripe/stripe-php`升级到新的主要版本之前查看[Stripe 的 API 变更日志](https://docs.stripe.com/changelog)。

<a name="installation"></a>
## 安装

首先，使用Composer包管理器安装 Stripe 的Cashier包：

```shell
composer require laravel/cashier
```

安装包后，使用`vendor:publish` Artisan命令发布Cashier的迁移：

```shell
php artisan vendor:publish --tag="cashier-migrations"
```

然后，迁移您的数据库：

```shell
php artisan migrate
```

Cashier的迁移将向您的`users`表添加几列。他们还将创建一个新的`subscriptions`表来保存所有客户的订阅，并创建一个`subscription_items`表来保存多个价格的订阅。

如果您愿意，也可以使用`vendor:publish` Artisan命令发布Cashier的配置文件：

```shell
php artisan vendor:publish --tag="cashier-config"
```

最后，为确保Cashier正确处理所有Stripe事件，请记住[配置Cashier的webhook处理](#handling-stripe-webhooks)。

> [!WARNING]
> Stripe 建议用于存储 Stripe 标识符的任何列都应区分大小写。因此，使用MySQL时应确保将`stripe_id`列的列排序规则设置为`utf8_bin`。有关这方面的更多信息可以在[条纹文档](https://stripe.com/docs/upgrades#what-changes-does-stripe-consider-to-be-backwards-compatible)中找到。

<a name="configuration"></a>
## 配置

<a name="billable-model"></a>
### 计费模型

在使用Cashier之前，将`Billable`trait添加到您的计费模型定义中。通常，这将是`App\Models\User`模型。此trait提供了各种方法来允许您执行常见的计费任务，例如创建订阅、应用优惠券和更新付款方式信息：

```php
use Laravel\Cashier\Billable;

class User extends Authenticatable
{
    use Billable;
}
```

Cashier假设您的计费模型将是随Laravel一起提供的`App\Models\User`类。如果您想更改此设置，可以通过`useCustomerModel`方法指定不同的模型。该方法通常应该在`AppServiceProvider`类的`boot`方法中调用：

```php
use App\Models\Cashier\User;
use Laravel\Cashier\Cashier;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Cashier::useCustomerModel(User::class);
}
```

> [!WARNING]
> 如果您使用的模型不是Laravel提供的`App\Models\User`模型，则需要发布并更改提供的[Cashier 迁徙](#installation)以匹配您的替代模型的表名称。

<a name="api-keys"></a>
### API 密钥

接下来，您应该在应用程序的`.env`文件中配置 Stripe API 密钥。您可以从 Stripe 控制面板检索您的 Stripe API 密钥：

```ini
STRIPE_KEY=your-stripe-key
STRIPE_SECRET=your-stripe-secret
STRIPE_WEBHOOK_SECRET=your-stripe-webhook-secret
```

> [!WARNING]
> 您应该确保应用程序的`.env`文件中定义了`STRIPE_WEBHOOK_SECRET`环境变量，因为该变量用于确保传入的 webhook 实际上来自 Stripe。

<a name="currency-configuration"></a>
### 货币配置

默认Cashier货币是美元 (USD)。您可以通过在应用程序的`.env`文件中设置`CASHIER_CURRENCY`环境变量来更改默认货币：

```ini
CASHIER_CURRENCY=eur
```

除了配置Cashier的货币之外，您还可以指定在格式化货币值以在发票上显示时使用的区域设置。在内部，Cashier利用[PHP的`NumberFormatter`班级](https://www.php.net/manual/en/class.numberformatter.php)来设置货币区域：

```ini
CASHIER_CURRENCY_LOCALE=nl_BE
```

> [!WARNING]
> 为了使用除`en`以外的区域设置，请确保在您的服务器上安装并配置了`ext-intl` PHP扩展。

<a name="tax-configuration"></a>
### 税务配置

感谢[条纹税](https://stripe.com/tax)，可以自动计算 Stripe 生成的所有发票的税费。您可以通过调用应用程序`App\Providers\AppServiceProvider`类的`boot`方法中的`calculateTaxes`方法来启用自动计税：

```php
use Laravel\Cashier\Cashier;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Cashier::calculateTaxes();
}
```

启用税务计算后，任何新订阅和生成的任何一次性发票都将收到自动税务计算。

为了使此功能正常工作，您的客户的账单详细信息（例如客户的姓名、地址和税号）需要同步到 Stripe。您可以使用Cashier提供的[客户数据同步](#syncing-customer-data-with-stripe)和[税号](#tax-ids)方法来完成此操作。

<a name="logging"></a>
### 日志

Cashier允许您指定记录致命Stripe错误时使用的日志通道。您可以通过在应用程序的`.env`文件中定义`CASHIER_LOGGER`环境变量来指定日志通道：

```ini
CASHIER_LOGGER=stack
```

对 Stripe 的 API 调用生成的异常将通过应用程序的默认日志通道记录。

<a name="using-custom-models"></a>
### 使用自定义模型

您可以自由地扩展Cashier内部使用的模型，通过定义自己的模型并扩展相应的Cashier模型：

```php
use Laravel\Cashier\Subscription as CashierSubscription;

class Subscription extends CashierSubscription
{
    // ...
}
```

定义模型后，您可以通过`Laravel\Cashier\Cashier`类指示Cashier使用您的自定义模型。通常，您应该在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中告知Cashier您的自定义模型：

```php
use App\Models\Cashier\Subscription;
use App\Models\Cashier\SubscriptionItem;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Cashier::useSubscriptionModel(Subscription::class);
    Cashier::useSubscriptionItemModel(SubscriptionItem::class);
}
```

<a name="quickstart"></a>
## 快速入门

<a name="quickstart-selling-products"></a>
### 销售产品

> [!NOTE]
> 在使用 Stripe Checkout 之前，您应该在 Stripe 仪表板中定义具有固定价格的产品。另外，您应该[配置Cashier的webhook处理](#handling-stripe-webhooks)。

通过应用程序提供产品和订阅计费可能会令人生畏。然而，借助Cashier和[条纹结账](https://stripe.com/payments/checkout)，您可以轻松构建现代、强大的支付集成。

为了向客户收取一次性、一次性费用的产品费用，我们将利用Cashier将客户引导至 Stripe Checkout，他们将在其中提供付款详细信息并确认购买。通过 Checkout 付款后，客户将被重定向到您在应用程序中选择的成功 URL：

```php
use Illuminate\Http\Request;

Route::get('/checkout', function (Request $request) {
    $stripePriceId = 'price_deluxe_album';

    $quantity = 1;

    return $request->user()->checkout([$stripePriceId => $quantity], [
        'success_url' => route('checkout-success'),
        'cancel_url' => route('checkout-cancel'),
    ]);
})->name('checkout');

Route::view('/checkout/success', 'checkout.success')->name('checkout-success');
Route::view('/checkout/cancel', 'checkout.cancel')->name('checkout-cancel');
```

正如您在上面的示例中所看到的，我们将利用Cashier提供的`checkout`方法将客户重定向到 Stripe Checkout 以获取给定的“价格标识符”。使用Stripe时，“价格”参见[特定产品的规定价格](https://stripe.com/docs/products-prices/how-products-and-prices-work)。

如有必要，`checkout`方法将自动在 Stripe 中创建一个客户，并将该 Stripe 客户记录连接到应用程序数据库中的相应用户。完成结帐会话后，客户将被重定向到专用的成功或取消页面，您可以在其中向客户显示信息消息。

<a name="providing-meta-data-to-stripe-checkout"></a>
#### 向 Stripe Checkout 提供元数据

销售产品时，通常通过您自己的应用程序定义的`Cart`和`Order`模型来跟踪已完成的订单和购买的产品。将客户重定向到 Stripe Checkout 来完成购买时，您可能需要提供现有订单标识符，以便在客户重定向回您的应用程序时，您可以将已完成的购买与相应的订单关联起来。

为此，您可以向`checkout`方法提供一个`metadata`数组。让我们想象一下，当用户开始结账过程时，我们的应用程序中会创建一个待处理的`Order`。请记住，本例中的`Cart`和`Order`模型只是说明性的，并非由Cashier提供。您可以根据自己的应用程序的需求自由实现这些概念：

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

    return $request->user()->checkout($order->price_ids, [
        'success_url' => route('checkout-success').'?session_id={CHECKOUT_SESSION_ID}',
        'cancel_url' => route('checkout-cancel'),
        'metadata' => ['order_id' => $order->id],
    ]);
})->name('checkout');
```

正如您在上面的示例中所看到的，当用户开始结帐流程时，我们将向`checkout`方法提供所有购物车/订单的关联 Stripe 价格标识符。当然，您的应用程序负责将这些商品与“购物车”或客户添加的订单相关联。我们还通过`metadata`数组向 Stripe Checkout 会话提供订单 ID。最后，我们在结帐成功路由中添加了`CHECKOUT_SESSION_ID`模板变量。当 Stripe 将客户重定向回您的应用程序时，此模板变量将自动填充结帐会话 ID。

接下来，让我们构建 Checkout 成功路由。这是用户通过 Stripe Checkout 完成购买后将被重定向到的路由。在此路径中，我们可以检索 Stripe Checkout 会话 ID 和关联的 Stripe Checkout 实例，以便访问我们提供的元数据并相应更新客户的订单：

```php
use App\Models\Order;
use Illuminate\Http\Request;
use Laravel\Cashier\Cashier;

Route::get('/checkout/success', function (Request $request) {
    $sessionId = $request->get('session_id');

    if ($sessionId === null) {
        return;
    }

    $session = Cashier::stripe()->checkout->sessions->retrieve($sessionId);

    if ($session->payment_status !== 'paid') {
        return;
    }

    $orderId = $session['metadata']['order_id'] ?? null;

    $order = Order::findOrFail($orderId);

    $order->update(['status' => 'completed']);

    return view('checkout-success', ['order' => $order]);
})->name('checkout-success');
```

关于[Checkout 会话对象包含的数据](https://stripe.com/docs/api/checkout/sessions/object)的更多信息请参考Stripe的文档。

<a name="quickstart-selling-subscriptions"></a>
### 销售订阅

> [!NOTE]
> 在使用 Stripe Checkout 之前，您应该在 Stripe 仪表板中定义具有固定价格的产品。另外，您应该[配置Cashier的webhook处理](#handling-stripe-webhooks)。

通过应用程序提供产品和订阅计费可能会令人生畏。然而，借助Cashier和[条纹结账](https://stripe.com/payments/checkout)，您可以轻松构建现代、强大的支付集成。

要了解如何使用Cashier和 Stripe Checkout 销售订阅，让我们考虑具有基本月度 (`price_basic_monthly`) 和年度 (`price_basic_yearly`) 计划的订阅服务的简单场景。在我们的 Stripe 仪表板中，这两个价格可以分组在“基本”产品 (`pro_basic`) 下。此外，我们的订阅服务可能会提供专家计划，如`pro_expert`。

首先，让我们了解客户如何订阅我们的服务。当然，您可以想象客户可能会在我们的应用程序定价页面上单击基本计划的“订阅”按钮。此按钮或链接应将用户引导至Laravel路由，该路由为其选择的计划创建 Stripe Checkout 会话：

```php
use Illuminate\Http\Request;

Route::get('/subscription-checkout', function (Request $request) {
    return $request->user()
        ->newSubscription('default', 'price_basic_monthly')
        ->trialDays(5)
        ->allowPromotionCodes()
        ->checkout([
            'success_url' => route('your-success-route'),
            'cancel_url' => route('your-cancel-route'),
        ]);
});
```

正如您在上面的示例中看到的，我们会将客户重定向到 Stripe Checkout 会话，这将允许他们订阅我们的基本计划。成功结账或取消后，客户将被重定向回我们提供给`checkout`方法的URL。要知道他们的订阅何时真正开始（因为某些付款方式需要几秒钟的时间来处理），我们还需要[配置Cashier的webhook处理](#handling-stripe-webhooks)。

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
            return redirect('/billing');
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

当然，客户可能希望将其订阅计划更改为其他产品或“级别”。最简单的方法是引导客户访问 Stripe 的[客户计费门户](https://stripe.com/docs/no-code/customer-portal)，它提供托管用户界面，允许客户下载发票、更新付款方式以及更改订阅计划。

首先，在您的应用程序中定义一个链接或按钮，将用户引导至Laravel路由，我们将利用该路由来启动计费门户会话：

```blade
<a href="{{ route('billing') }}">
    Billing
</a>
```

接下来，我们定义启动 Stripe 客户计费门户会话并将用户重定向到门户的路由。 `redirectToBillingPortal`方法接受用户退出门户时应返回的 URL：

```php
use Illuminate\Http\Request;

Route::get('/billing', function (Request $request) {
    return $request->user()->redirectToBillingPortal(route('dashboard'));
})->middleware(['auth'])->name('billing');
```

> [!NOTE]
> 只要您配置了Cashier的 webhook 处理，Cashier就会通过检查来自 Stripe 的传入 webhook，自动保持应用程序的Cashier相关数据库表同步。因此，例如，当用户通过 Stripe 的客户计费门户取消订阅时，Cashier将收到相应的 Webhook 并在应用程序的数据库中将订阅标记为“已取消”。

<a name="customers"></a>
## 客户

<a name="retrieving-customers"></a>
### 检索客户

您可以使用`Cashier::findBillable`方法通过 Stripe ID 检索客户。此方法将返回计费模型的实例：

```php
use Laravel\Cashier\Cashier;

$user = Cashier::findBillable($stripeId);
```

<a name="creating-customers"></a>
### 创造客户

有时，您可能希望在不开始订阅的情况下创建 Stripe 客户。您可以使用`createAsStripeCustomer`方法来完成此操作：

```php
$stripeCustomer = $user->createAsStripeCustomer();
```

在 Stripe 中创建客户后，您可以稍后开始订阅。您可以提供可选的`$options`数组来传入任何附加的[Stripe API 支持的客户创建参数](https://stripe.com/docs/api/customers/create)：

```php
$stripeCustomer = $user->createAsStripeCustomer($options);
```

如果您想返回计费模型的 Stripe 客户对象，可以使用`asStripeCustomer`方法：

```php
$stripeCustomer = $user->asStripeCustomer();
```

如果您想检索给定计费模型的 Stripe 客户对象，但不确定该计费模型是否已经是 Stripe 内的客户，则可以使用`createOrGetStripeCustomer`方法。如果 Stripe 中尚不存在，此方法将创建一个新客户：

```php
$stripeCustomer = $user->createOrGetStripeCustomer();
```

<a name="updating-customers"></a>
### 更新客户

有时，您可能希望直接向 Stripe 客户更新附加信息。您可以使用`updateStripeCustomer`方法来完成此操作。该方法接受[Stripe API 支持的客户更新选项](https://stripe.com/docs/api/customers/update)的数组：

```php
$stripeCustomer = $user->updateStripeCustomer($options);
```

<a name="balances"></a>
### 余额

Stripe 允许您贷记或借记客户的“余额”。稍后，该余额将记入新发票的贷方或借方。要检查客户的总余额，您可以使用您的计费模型上可用的`balance`方法。 `balance`方法将返回以客户货币表示的余额的格式化字符串：

```php
$balance = $user->balance();
```

要记入客户的余额，您可以向`creditBalance`方法提供一个值。如果您愿意，您还可以提供描述：

```php
$user->creditBalance(500, 'Premium customer top-up.');
```

为`debitBalance`方法提供一个值将扣除客户的余额：

```php
$user->debitBalance(300, 'Bad usage penalty.');
```

`applyBalance`方法将为客户创建新的客户余额事务。您可以使用`balanceTransactions`方法检索这些事务记录，这可能有助于提供贷记和借记日志供客户查看：

```php
// Retrieve all transactions...
$transactions = $user->balanceTransactions();

foreach ($transactions as $transaction) {
    // Transaction amount...
    $amount = $transaction->amount(); // $2.31

    // Retrieve the related invoice when available...
    $invoice = $transaction->invoice();
}
```

<a name="tax-ids"></a>
### 税号

Cashier提供了一种管理客户税号的简单方法。例如，`taxIds`方法可用于检索作为集合分配给客户的所有[税号](https://stripe.com/docs/api/customer_tax_ids/object)：

```php
$taxIds = $user->taxIds();
```

您还可以通过标识符检索客户的特定税号：

```php
$taxId = $user->findTaxId('txi_belgium');
```

您可以通过向`createTaxId`方法提供有效的[类型](https://stripe.com/docs/api/customer_tax_ids/object#tax_id_object-type)和值来创建新的税号：

```php
$taxId = $user->createTaxId('eu_vat', 'BE0123456789');
```

`createTaxId`方法将立即将增值税 ID 添加到客户的帐户中。 [增值税 ID 的验证也由 Stripe 完成](https://stripe.com/docs/invoicing/customer/tax-ids#validation)；然而，这是一个异步过程。您可以通过订阅`customer.tax_id.updated`webhook 事件并检查[增值税号`verification`参数](https://stripe.com/docs/api/customer_tax_ids/object#tax_id_object-verification)来收到验证更新的通知。有关处理webhooks的更多信息，请参阅[有关定义 Webhook 处理函数的文档](#handling-stripe-webhooks)。

您可以使用`deleteTaxId`方法删除税号：

```php
$user->deleteTaxId('txi_belgium');
```

<a name="syncing-customer-data-with-stripe"></a>
### 将客户数据与 Stripe 同步

通常，当您的应用程序的用户更新他们的姓名、电子邮件地址或 Stripe 也存储的其他信息时，您应该将更新通知 Stripe。通过这样做，Stripe 的信息副本将与您的应用程序同步。

要自动执行此操作，您可以在计费模型上定义一个事件监听器，该事件监听器对模型的`updated`事件做出反应。然后，在事件监听器中，您可以调用模型上的`syncStripeCustomerDetails`方法：

```php
use App\Models\User;
use function Illuminate\Events\queueable;

/**
 * The "booted" method of the model.
 */
protected static function booted(): void
{
    static::updated(queueable(function (User $customer) {
        if ($customer->hasStripeId()) {
            $customer->syncStripeCustomerDetails();
        }
    }));
}
```

现在，每次更新您的客户模型时，其信息都会与 Stripe 同步。为了方便起见，Cashier会在初次创建客户时自动将您的客户信息与 Stripe 同步。

您可以通过覆盖Cashier提供的各种方法来自定义用于将客户信息同步到Stripe的列。例如，您可以重写`stripeName`方法来自定义Cashier将客户信息同步到Stripe时应被视为客户“姓名”的属性：

```php
/**
 * Get the customer name that should be synced to Stripe.
 */
public function stripeName(): string|null
{
    return $this->company_name;
}
```

同样，您可以覆盖`stripeEmail`、`stripePhone`（最多 20 个字符）、`stripeAddress`和`stripePreferredLocales`方法。这些方法会在[更新 Stripe 客户对象](https://stripe.com/docs/api/customers/update)时将信息同步到相应的客户参数中。如果您希望完全控制客户信息同步过程，您可以覆盖`syncStripeCustomerDetails`方法。

<a name="billing-portal"></a>
### 计费门户

Stripe 提供[设置计费门户的简单方法](https://stripe.com/docs/billing/subscriptions/customer-portal)，以便您的客户可以管理他们的订阅、付款方式并查看他们的账单历史记录。您可以通过从控制器或路由调用计费模型上的`redirectToBillingPortal`方法将用户重定向到计费门户：

```php
use Illuminate\Http\Request;

Route::get('/billing-portal', function (Request $request) {
    return $request->user()->redirectToBillingPortal();
});
```

默认情况下，当用户完成订阅管理后，他们将能够通过 Stripe 计费门户中的链接返回到应用程序的`home`路径。您可以通过将 URL 作为参数传递给`redirectToBillingPortal`方法来提供用户应返回的自定义 URL：

```php
use Illuminate\Http\Request;

Route::get('/billing-portal', function (Request $request) {
    return $request->user()->redirectToBillingPortal(route('billing'));
});
```

如果您想生成计费门户的 URL 而不生成 HTTP 重定向响应，您可以调用`billingPortalUrl`方法：

```php
$url = $request->user()->billingPortalUrl(route('billing'));
```

<a name="payment-methods"></a>
## 付款方式

<a name="storing-payment-methods"></a>
### 存储付款方式

为了使用 Stripe 创建订阅或执行“一次性”收费，您的应用程序需要安全地收集客户的付款详细信息。用于实现此目的的方法会有所不同，具体取决于您是计划存储未来订阅的付款方式还是立即处理单笔费用，因此我们将在下面检查这两种方法。

Stripe的[支付要素](https://stripe.com/docs/payments/payment-element)可用于支持多种支付方式，例如卡、Apple Pay、Google Pay、iDEAL。

<a name="payment-element-for-subscriptions"></a>
#### 订阅的付款要素

首先，创建一个安装意图并将其传递到您的视图：

```php
return view('subscribe', [
    'intent' => $user->createSetupIntent()
]);
```

使用Setup Intent的`client_secret`挂载支付元素：

```html
<div id="payment-element"></div>
<button id="submit">Subscribe</button>

<script src="https://js.stripe.com/v3/"></script>
<script>
    const stripe = Stripe('stripe-public-key');

    const elements = stripe.elements({
        clientSecret: '{{ $intent->client_secret }}'
    });

    const paymentElement = elements.create('payment');

    paymentElement.mount('#payment-element');

    document.getElementById('submit').addEventListener('click', async () => {
        const { error } = await stripe.confirmSetup({
            elements,
            confirmParams: {
                return_url: '{{ route("subscription.complete") }}',
            },
        });

        if (error) {
            // Display "error.message" to the user...
        }
    });
</script>
```

Stripe 重定向到您的`return_url`后，`setup_intent`ID 将可作为查询字符串参数使用。您可以使用此值来检索付款方式并创建订阅：

```php
use Illuminate\Http\Request;

Route::get('/subscription/complete', function (Request $request) {
    $setupIntent = $request->user()->findSetupIntent(
        $request->setup_intent
    );

    $paymentMethod = $setupIntent->payment_method;

    $request->user()
        ->newSubscription('default', 'price_xxx')
        ->create($paymentMethod);

    return redirect('/dashboard');
})->name('subscription.complete');
```

如果您使用付款元素更新客户的默认付款方式而不是创建订阅，则可以将付款方式标识符传递给[`updateDefaultPaymentMethod`](#updating-the-default-payment-method)方法。

<a name="payment-element-for-single-charges"></a>
#### 单次费用的支付要素

对于一次性付款，请使用Cashier的`pay`方法创建付款意向。通常，您应该将付款意向 ID 存储在应用程序的相应订单上，以便在 Stripe 将客户重定向回您的应用程序后可以检索订单。以下示例假设您的应用程序有一个包含`user_id`、`amount`、`status`和`stripe_payment_intent_id`列的`Order`模型：

```php
use App\Models\Order;
use Illuminate\Http\Request;

Route::post('/pay', function (Request $request) {
    $amount = 1000;

    $payment = $request->user()->pay($amount);

    $order = Order::create([
        'user_id' => $request->user()->id,
        'amount' => $amount,
        'status' => 'pending',
        'stripe_payment_intent_id' => $payment->id,
    ]);

    return view('checkout', [
        'clientSecret' => $payment->client_secret,
        'order' => $order,
    ]);
});
```

然后，安装支付元件并确认支付：

```html
<div id="payment-element"></div>
<button id="submit">Pay Now</button>

<script src="https://js.stripe.com/v3/"></script>
<script>
    const stripe = Stripe('stripe-public-key');

    const elements = stripe.elements({
        clientSecret: '{{ $clientSecret }}'
    });

    const paymentElement = elements.create('payment');

    paymentElement.mount('#payment-element');

    document.getElementById('submit').addEventListener('click', async () => {
        const { error } = await stripe.confirmPayment({
            elements,
            confirmParams: {
                return_url: '{{ route("payment.complete") }}',
            },
        });

        if (error) {
            // Display "error.message" to the user...
        }
    });
</script>
```

重定向后，您可以使用`payment_intent`查询字符串参数来检索相应的订单和付款意图。在履行订单之前，您应该验证订单属于经过身份验证的客户，并且付款意向属于经过身份验证的客户并且已成功：

```php
use App\Models\Order;
use Illuminate\Http\Request;

Route::get('/payment/complete', function (Request $request) {
    $order = Order::where('user_id', $request->user()->id)
        ->where('stripe_payment_intent_id', $request->payment_intent)
        ->firstOrFail();

    $paymentIntent = $request->user()
        ->stripe()
        ->paymentIntents
        ->retrieve($request->payment_intent);

    if ($paymentIntent->customer === $request->user()->stripe_id &&
        $paymentIntent->status === 'succeeded') {
        $order->update(['status' => 'paid']);

        // Fulfill the order...
    }

    return redirect('/dashboard');
})->name('payment.complete');
```

<a name="retrieving-payment-methods"></a>
### 检索付款方式

计费模型实例上的`paymentMethods`方法返回`Laravel\Cashier\PaymentMethod`个实例的集合：

```php
$paymentMethods = $user->paymentMethods();
```

默认情况下，此方法将返回每种类型的付款方式。要检索特定类型的付款方式，您可以将`type`作为参数传递给该方法：

```php
$paymentMethods = $user->paymentMethods('sepa_debit');
```

要检索客户的默认付款方式，可以使用`defaultPaymentMethod`方式：

```php
$paymentMethod = $user->defaultPaymentMethod();
```

您可以使用`findPaymentMethod`方法检索附加到计费模型的特定付款方式：

```php
$paymentMethod = $user->findPaymentMethod($paymentMethodId);
```

<a name="payment-method-presence"></a>
### 付款方式存在

要确定计费模型的帐户是否附加了默认付款方式，请调用`hasDefaultPaymentMethod`方法：

```php
if ($user->hasDefaultPaymentMethod()) {
    // ...
}
```

您可以使用`hasPaymentMethod`方法来确定计费模型是否至少有一种附加到其帐户的付款方式：

```php
if ($user->hasPaymentMethod()) {
    // ...
}
```

此方法将确定计费模型是否有任何付款方式。要确定模型是否存在特定类型的付款方式，您可以将`type`作为参数传递给该方法：

```php
if ($user->hasPaymentMethod('sepa_debit')) {
    // ...
}
```

<a name="updating-the-default-payment-method"></a>
### 更新默认付款方式

`updateDefaultPaymentMethod`方法可用于更新客户的默认付款方式信息。此方法接受 Stripe 付款方式标识符，并将新的付款方式指定为默认的计费付款方式：

```php
$user->updateDefaultPaymentMethod($paymentMethod);
```

要将您的默认付款方式信息与Stripe中客户的默认付款方式信息同步，您可以使用`updateDefaultPaymentMethodFromStripe`方法：

```php
$user->updateDefaultPaymentMethodFromStripe();
```

> [!WARNING]
> 客户的默认付款方式只能用于开具发票和创建新订阅。由于 Stripe 的限制，它可能无法用于单次收费。

<a name="adding-payment-methods"></a>
### 添加付款方式

要添加新的付款方式，您可以调用计费模型上的`addPaymentMethod`方法，并传递付款方式标识符：

```php
$user->addPaymentMethod($paymentMethod);
```

> [!NOTE]
> 要了解如何检索付款方式标识符，请查看[付款方式存储文档](#storing-payment-methods)。

<a name="deleting-payment-methods"></a>
### 删除付款方式

要删除付款方式，您可以在要删除的`Laravel\Cashier\PaymentMethod`实例上调用`delete`方法：

```php
$paymentMethod->delete();
```

`deletePaymentMethod`方法将从计费模型中删除特定的付款方式：

```php
$user->deletePaymentMethod('pm_visa');
```

`deletePaymentMethods`方式会删除该计费模型的所有支付方式信息：

```php
$user->deletePaymentMethods();
```

默认情况下，此方法将删除每种类型的付款方式。要删除特定类型的付款方式，您可以将`type`作为参数传递给该方法：

```php
$user->deletePaymentMethods('sepa_debit');
```

> [!WARNING]
> 如果用户有有效订阅，您的应用程序不应允许他们删除默认付款方式。

<a name="subscriptions"></a>
## 订阅

订阅提供了一种为客户设置定期付款的方法。 Cashier管理的Stripe订阅提供多种订阅价格、订阅数量、试用等支持。

<a name="creating-subscriptions"></a>
### 创建订阅

要创建订阅，请首先检索计费模型的实例，该实例通常是`App\Models\User`的实例。检索到模型实例后，您可以使用`newSubscription`方法创建模型的订阅：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $request->user()->newSubscription(
        'default', 'price_monthly'
    )->create($request->paymentMethodId);

    // ...
});
```

传递给`newSubscription`方法的第一个参数应该是订阅的内部类型。如果您的应用程序仅提供单一订阅，您可以将此称为`default`或`primary`。此订阅类型仅供内部应用程序使用，并不向用户显示。此外，它不应包含空格，并且在创建订阅后不应更改。第二个参数是用户订阅的具体价格。该值应与 Stripe 中的价格标识符相对应。

`create`方法接受[Stripe 支付方式标识符](#storing-payment-methods)或Stripe`PaymentMethod`对象，将开始订阅并使用可计费模型的Stripe客户ID和其他相关计费信息更新您的数据库。

> [!WARNING]
> 将支付方式标识符直接传递给`create`订阅方式也会自动将其添加到用户存储的支付方式中。

<a name="collecting-recurring-payments-via-invoice-emails"></a>
#### 通过发票电子邮件收取定期付款

您可以指示 Stripe 在每次定期付款到期时通过电子邮件向客户发送发票，而不是自动收取客户的定期付款。然后，客户可以在收到发票后手动支付发票。通过发票收取定期付款时，客户无需预先提供付款方式：

```php
$user->newSubscription('default', 'price_monthly')->createAndSendInvoice();
```

客户在取消订阅之前必须支付发票的时间由`days_until_due`选项决定。默认情况下，这是 30 天；但是，如果您愿意，您可以为此选项提供特定值：

```php
$user->newSubscription('default', 'price_monthly')->createAndSendInvoice([], [
    'days_until_due' => 30
]);
```

<a name="subscription-quantities"></a>
#### 数量

如果您想在创建订阅时为价格设置特定的[数量](https://stripe.com/docs/billing/subscriptions/quantities)，则应在创建订阅之前调用订阅构建器上的`quantity`方法：

```php
$user->newSubscription('default', 'price_monthly')
    ->quantity(5)
    ->create($paymentMethod);
```

<a name="additional-details"></a>
#### 其他细节

如果您想指定 Stripe 支持的附加[顾客](https://stripe.com/docs/api/customers/create)或[订阅](https://stripe.com/docs/api/subscriptions/create)选项，您可以将它们作为第二个和第三个参数传递给`create`方法：

```php
$user->newSubscription('default', 'price_monthly')->create($paymentMethod, [
    'email' => $email,
], [
    'metadata' => ['note' => 'Some extra information.'],
]);
```

<a name="coupons"></a>
#### 优惠券

如果您想在创建订阅时使用优惠券，可以使用`withCoupon`方法：

```php
$user->newSubscription('default', 'price_monthly')
    ->withCoupon('code')
    ->create($paymentMethod);
```

或者，如果您想应用[条纹优惠码](https://stripe.com/docs/billing/subscriptions/discounts/codes)，您可以使用`withPromotionCode`的方法：

```php
$user->newSubscription('default', 'price_monthly')
    ->withPromotionCode('promo_code_id')
    ->create($paymentMethod);
```

给定的优惠码 ID 应是分配给优惠码的 Stripe API ID，而不是面向客户的优惠码。如果您需要根据给定的面向客户的优惠码查找优惠码ID，您可以使用`findPromotionCode`方法：

```php
// Find a promotion code ID by its customer facing code...
$promotionCode = $user->findPromotionCode('SUMMERSALE');

// Find an active promotion code ID by its customer facing code...
$promotionCode = $user->findActivePromotionCode('SUMMERSALE');
```

上例中，返回的`$promotionCode`对象是`Laravel\Cashier\PromotionCode`的实例。这个类装饰一个底层的`Stripe\PromotionCode`对象。您可以通过调用`coupon`方法获取优惠码相关优惠券：

```php
$coupon = $user->findPromotionCode('SUMMERSALE')->coupon();
```

优惠券实例允许您确定折扣金额以及优惠券是否代表固定折扣或基于百分比的折扣：

```php
if ($coupon->isPercentage()) {
    return $coupon->percentOff().'%'; // 21.5%
} else {
    return $coupon->amountOff(); // $5.99
}
```

您还可以检索当前应用于客户或订阅的折扣：

```php
$discount = $billable->discount();

$discount = $subscription->discount();
```

返回的`Laravel\Cashier\Discount`实例装饰底层`Stripe\Discount`对象实例。您可以通过调用`coupon`方法获取与该折扣相关的优惠券：

```php
$coupon = $subscription->discount()->coupon();
```

如果您想为客户或订阅应用新的优惠券或优惠码，您可以通过`applyCoupon`或`applyPromotionCode`方法进行操作：

```php
$billable->applyCoupon('coupon_id');
$billable->applyPromotionCode('promotion_code_id');

$subscription->applyCoupon('coupon_id');
$subscription->applyPromotionCode('promotion_code_id');
```

请记住，您应该使用分配给优惠码的 Stripe API ID，而不是面向客户的优惠码。在给定时间只能将一张优惠券或优惠码应用于客户或订阅。

有关此主题的更多信息，请参阅有关[优惠券](https://stripe.com/docs/billing/subscriptions/coupons)和[优惠码](https://stripe.com/docs/billing/subscriptions/coupons/codes)的 Stripe 文档。

<a name="adding-subscriptions"></a>
#### 添加订阅

如果您想向已有默认付款方式的客户添加订阅，您可以在订阅构建器上调用`add`方法：

```php
use App\Models\User;

$user = User::find(1);

$user->newSubscription('default', 'price_monthly')->add();
```

<a name="creating-subscriptions-from-the-stripe-dashboard"></a>
#### 从 Stripe 仪表板创建订阅

您还可以从 Stripe 仪表板本身创建订阅。执行此操作时，Cashier将同步新添加的订阅并为其分配类型`default`。要自定义分配给仪表板创建的订阅的订阅类型，[定义 webhook 事件处理函数](#defining-webhook-event-handlers)。

此外，您只能通过 Stripe 仪表板创建一种类型的订阅。如果您的应用程序提供使用不同类型的多个订阅，则只能通过 Stripe 仪表板添加一种类型的订阅。

最后，您应该始终确保应用程序提供的每种订阅类型仅添加一个活动订阅。如果客户有两个`default`订阅，则Cashier只会使用最近添加的订阅，即使这两个订阅都会与您的应用程序数据库同步。

<a name="checking-subscription-status"></a>
### 检查订阅状态

一旦客户订阅了您的应用程序，您就可以使用各种便捷的方法轻松检查他们的订阅状态。首先，如果客户有有效订阅，则`subscribed`方法返回`true`，即使该订阅当前处于试用期内。 `subscribed`方法接受订阅的类型作为其第一个参数：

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
        if ($request->user() && ! $request->user()->subscribed('default')) {
            // This user is not a paying customer...
            return redirect('/billing');
        }

        return $next($request);
    }
}
```

如果您想判断用户是否仍在试用期内，可以使用`onTrial`方法。此方法可用于确定是否应向用户显示警告，表明他们仍处于试用期：

```php
if ($user->subscription('default')->onTrial()) {
    // ...
}
```

`subscribedToProduct`方法可用于根据给定的 Stripe 产品的标识符来确定用户是否订阅了给定的产品。在 Stripe 中，产品是价格的集合。在此示例中，我们将确定用户的`default`订阅是否主动订阅了应用程序的“高级”产品。给定的 Stripe 产品标识符应与 Stripe 仪表板中的产品标识符之一相对应：

```php
if ($user->subscribedToProduct('prod_premium', 'default')) {
    // ...
}
```

通过向`subscribedToProduct`方法传递一个数组，您可以确定用户的`default`订阅是主动订阅应用程序的“基本”还是“高级”产品：

```php
if ($user->subscribedToProduct(['prod_basic', 'prod_premium'], 'default')) {
    // ...
}
```

`subscribedToPrice`方法可用于确定客户的订阅是否对应于给定的价格 ID：

```php
if ($user->subscribedToPrice('price_basic_monthly', 'default')) {
    // ...
}
```

`recurring`方法可用于判断用户当前是否已订阅且不再处于试用期内：

```php
if ($user->subscription('default')->recurring()) {
    // ...
}
```

> [!WARNING]
> 如果用户有两个相同类型的订阅，则`subscription`方法将始终返回最新的订阅。例如，某个用户可能有两条类型为`default`的订阅记录；然而，其中一个订阅可能是旧的、过期的订阅，而另一个是当前的、活动的订阅。最新的订阅将始终被返回，而较旧的订阅将保留在数据库中以供历史回顾。

<a name="cancelled-subscription-status"></a>
#### 取消订阅状态

判断用户是否曾经是活跃订阅者但已经取消订阅，可以使用`canceled`方法：

```php
if ($user->subscription('default')->canceled()) {
    // ...
}
```

您还可以确定用户是否已取消订阅，但仍处于“宽限期”，直到订阅完全到期。例如，如果用户在 3 月 5 日取消了原定于 3 月 10 日到期的订阅，则该用户将处于“宽限期”直至 3 月 10 日。注意，此时`subscribed`方法仍然返回`true`：

```php
if ($user->subscription('default')->onGracePeriod()) {
    // ...
}
```

判断用户是否已取消订阅且不再处于“宽限期”内，可以使用`ended`方法：

```php
if ($user->subscription('default')->ended()) {
    // ...
}
```

<a name="incomplete-and-past-due-status"></a>
#### 不完整和逾期状态

如果订阅在创建后需要二次付款操作，则该订阅将被标记为`incomplete`。订阅状态存储在Cashier的`subscriptions`数据库表的`stripe_status`列中。

同样，如果兑换价格时需要进行二次支付，则认购将被标记为`past_due`。当您的订阅处于这两种状态之一时，只有在客户确认付款后，订阅才会生效。确定订阅是否有未完成的付款可以使用计费模型或订阅实例上的`hasIncompletePayment`方法来完成：

```php
if ($user->hasIncompletePayment('default')) {
    // ...
}

if ($user->subscription('default')->hasIncompletePayment()) {
    // ...
}
```

当订阅有未完成的付款时，您应该将用户引导至Cashier的付款确认页面，并传递`latestPayment`标识符。您可以使用订阅实例上可用的`latestPayment`方法来检索该标识符：

```html
<a href="{{ route('cashier.payment', $subscription->latestPayment()->id) }}">
    Please confirm your payment.
</a>
```

如果您希望订阅处于`past_due`或`incomplete`状态时仍被视为有效，您可以使用Cashier提供的`keepPastDueSubscriptionsActive`和`keepIncompleteSubscriptionsActive`方法。通常，这些方法应该在`App\Providers\AppServiceProvider`的`register`方法中调用：

```php
use Laravel\Cashier\Cashier;

/**
 * Register any application services.
 */
public function register(): void
{
    Cashier::keepPastDueSubscriptionsActive();
    Cashier::keepIncompleteSubscriptionsActive();
}
```

> [!WARNING]
> 当订阅处于`incomplete`状态时，在确认付款之前无法更改。因此，当订阅处于`incomplete`状态时，`swap`和`updateQuantity`方法会抛出异常。

<a name="subscription-scopes"></a>
#### 订阅范围

大多数订阅状态也可用作查询范围，以便您可以轻松地查询数据库以查找处于给定状态的订阅：

```php
// Get all active subscriptions...
$subscriptions = Subscription::query()->active()->get();

// Get all of the canceled subscriptions for a user...
$subscriptions = $user->subscriptions()->canceled()->get();
```

下面提供了可用范围的完整列表：

```php
Subscription::query()->active();
Subscription::query()->canceled();
Subscription::query()->ended();
Subscription::query()->incomplete();
Subscription::query()->notCanceled();
Subscription::query()->notOnGracePeriod();
Subscription::query()->notOnTrial();
Subscription::query()->onGracePeriod();
Subscription::query()->onTrial();
Subscription::query()->pastDue();
Subscription::query()->recurring();
```

<a name="changing-prices"></a>
### 价格变动

客户订阅您的应用程序后，他们有时可能想要更改为新的订阅价格。要将客户切换到新价格，请将 Stripe 价格的标识符传递给`swap`方法。交换价格时，假设用户希望重新激活先前取消的订阅。给定的价格标识符应与 Stripe 仪表板中可用的 Stripe 价格标识符相对应：

```php
use App\Models\User;

$user = App\Models\User::find(1);

$user->subscription('default')->swap('price_yearly');
```

如果客户正在试用，试用期将保持不变。此外，如果订阅存在“数量”，则该数量也将得到维护。

如果您想调换价格并取消客户当前的任何试用期，您可以调用`skipTrial`方法：

```php
$user->subscription('default')
    ->skipTrial()
    ->swap('price_yearly');
```

如果您想调换价格并立即向客户开具发票，而不是等待下一个计费周期，您可以使用`swapAndInvoice`方法：

```php
$user = User::find(1);

$user->subscription('default')->swapAndInvoice('price_yearly');
```

<a name="prorations"></a>
#### 按比例分配

默认情况下，Stripe 在价格之间交换时按比例收取费用。 `noProrate`方法可用于更新订阅价格而不按比例分配费用：

```php
$user->subscription('default')->noProrate()->swap('price_yearly');
```

有关认购比例的更多信息，请参阅[条纹文档](https://stripe.com/docs/billing/subscriptions/prorations)。

> [!WARNING]
> 在`swapAndInvoice`方法之前执行`noProrate`方法不会对比例产生影响。总会开具发票。

<a name="subscription-quantity"></a>
### 认购数量

有时订阅会受到“数量”的影响。例如，项目管理应用程序可能对每个项目每月收取 10 美元的费用。您可以使用`incrementQuantity`和`decrementQuantity`方法轻松增加或减少您的认购数量：

```php
use App\Models\User;

$user = User::find(1);

$user->subscription('default')->incrementQuantity();

// Add five to the subscription's current quantity...
$user->subscription('default')->incrementQuantity(5);

$user->subscription('default')->decrementQuantity();

// Subtract five from the subscription's current quantity...
$user->subscription('default')->decrementQuantity(5);
```

或者，您可以使用`updateQuantity`方法设置具体数量：

```php
$user->subscription('default')->updateQuantity(10);
```

`noProrate`方法可用于更新订阅数量而不按比例分配费用：

```php
$user->subscription('default')->noProrate()->updateQuantity(10);
```

有关认购数量的更多信息，请参阅[条纹文档](https://stripe.com/docs/subscriptions/quantities)。

<a name="quantities-for-subscription-with-multiple-products"></a>
#### 多种产品的订阅数量

如果你的订阅是[订阅多个产品](#subscriptions-with-multiple-products)，你应该将你想要增加或减少的数量的价格ID作为第二个参数传递给增量/减量方法：

```php
$user->subscription('default')->incrementQuantity(1, 'price_chat');
```

<a name="subscriptions-with-multiple-products"></a>
### 多种产品的订阅

[订阅多个产品](https://stripe.com/docs/billing/subscriptions/multiple-products)允许您将多个计费产品分配给单个订阅。例如，假设您正在构建一个客户服务“帮助台”应用程序，其基本订阅价格为每月 10 美元，但提供实时聊天附加产品，每月额外支付 15 美元。多个产品的订阅信息存储在Cashier的`subscription_items`数据库表中。

您可以通过将价格数组作为第二个参数传递给`newSubscription`方法来为给定的订阅指定多个产品：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $request->user()->newSubscription('default', [
        'price_monthly',
        'price_chat',
    ])->create($request->paymentMethodId);

    // ...
});
```

在上面的示例中，客户的`default`订阅将附加两个价格。两种价格均按各自的计费间隔收取。如有需要，您可以使用`quantity`方式注明每个价格的具体数量：

```php
$user = User::find(1);

$user->newSubscription('default', ['price_monthly', 'price_chat'])
    ->quantity(5, 'price_chat')
    ->create($paymentMethod);
```

如果您想为现有订阅添加另一个价格，您可以调用订阅的`addPrice`方法：

```php
$user = User::find(1);

$user->subscription('default')->addPrice('price_chat');
```

上面的示例将添加新价格，并且将在下一个计费周期向客户收取费用。如果您想立即向客户计费您可以使用`addPriceAndInvoice`方式：

```php
$user->subscription('default')->addPriceAndInvoice('price_chat');
```

如果您想添加特定数量的价格，可以将数量作为`addPrice`或`addPriceAndInvoice`方法的第二个参数传递：

```php
$user = User::find(1);

$user->subscription('default')->addPrice('price_chat', 5);
```

您可以使用`removePrice`方法从订阅中删除价格：

```php
$user->subscription('default')->removePrice('price_chat');
```

> [!WARNING]
> 您不能删除订阅的最后价格。相反，您应该简单地取消订阅。

<a name="swapping-prices"></a>
#### 互换价格

您还可以更改包含多个产品的订阅所附加的价格。例如，假设客户拥有`price_basic`订阅和`price_chat`附加产品，并且您希望将客户从`price_basic`价格升级到`price_pro`价格：

```php
use App\Models\User;

$user = User::find(1);

$user->subscription('default')->swap(['price_pro', 'price_chat']);
```

执行上例时，删除`price_basic`的底层订阅项，保留`price_chat`的底层订阅项。另外，还创建了`price_pro`的新订阅项目。

您还可以通过将键/值对数组传递给`swap`方法来指定订阅项选项。例如，您可能需要指定订阅价格数量：

```php
$user = User::find(1);

$user->subscription('default')->swap([
    'price_pro' => ['quantity' => 5],
    'price_chat'
]);
```

如果您想交换订阅的单个价格，您可以使用订阅项目本身的`swap`方法来实现。如果您想保留订阅的其他价格的所有现有元数据，则此方法特别有用：

```php
$user = User::find(1);

$user->subscription('default')
    ->findItemOrFail('price_basic')
    ->swap('price_pro');
```

<a name="proration"></a>
#### 按比例分配

默认情况下，Stripe 在为多个产品的订阅添加或删除价格时将按比例收取费用。如果您想在不按比例分配的情况下进行价格调整，您应该将`noProrate`方法链接到您的价格操作上：

```php
$user->subscription('default')->noProrate()->removePrice('price_chat');
```

<a name="swapping-quantities"></a>
#### 数量

如果您想更新单个订阅价格的数量，您可以使用[现有数量方法](#subscription-quantity)，将价格 ID 作为附加参数传递给该方法：

```php
$user = User::find(1);

$user->subscription('default')->incrementQuantity(5, 'price_chat');

$user->subscription('default')->decrementQuantity(3, 'price_chat');

$user->subscription('default')->updateQuantity(10, 'price_chat');
```

> [!WARNING]
> 当订阅有多个价格时，`Subscription`模型上的`stripe_price`和`quantity`属性将为`null`。要访问各个价格属性，您应该使用`Subscription`模型上可用的`items`关系。

<a name="subscription-items"></a>
#### 订阅项目

当订阅有多个价格时，它将有多个订阅“项目”存储在数据库的`subscription_items`表中。您可以通过订阅上的`items`关系访问这些内容：

```php
use App\Models\User;

$user = User::find(1);

$subscriptionItem = $user->subscription('default')->items->first();

// Retrieve the Stripe price and quantity for a specific item...
$stripePrice = $subscriptionItem->stripe_price;
$quantity = $subscriptionItem->quantity;
```

您还可以使用`findItemOrFail`方法检索具体价格：

```php
$user = User::find(1);

$subscriptionItem = $user->subscription('default')->findItemOrFail('price_chat');
```

<a name="multiple-subscriptions"></a>
### 多重订阅

Stripe 允许您的客户同时拥有多个订阅。例如，您可能经营一家提供游泳订阅和举重订阅的健身房，并且每种订阅可能有不同的定价。当然，客户应该能够订阅其中一个或两个计划。

当您的应用程序创建订阅时，您可以将订阅的类型提供给`newSubscription`方法。该类型可以是表示用户正在启动的订阅类型的任何字符串：

```php
use Illuminate\Http\Request;

Route::post('/swimming/subscribe', function (Request $request) {
    $request->user()->newSubscription('swimming')
        ->price('price_swimming_monthly')
        ->create($request->paymentMethodId);

    // ...
});
```

在此示例中，我们为客户启动了每月的游泳订阅。但是，他们可能希望稍后更换为按年订阅。当调整客户的订阅时，我们可以简单地对`swimming`订阅的价格进行调换：

```php
$user->subscription('swimming')->swap('price_swimming_yearly');
```

当然，您也可以完全取消订阅：

```php
$user->subscription('swimming')->cancel();
```

<a name="usage-based-billing"></a>
### 基于使用量的计费

[基于使用量的计费](https://stripe.com/docs/billing/subscriptions/metered-billing)允许您根据客户在一个计费周期内的产品使用情况向他们收费。例如，您可以根据客户每月发送的短信或电子邮件的数量向他们收费。

要开始使用用量计费，您首先需要在 Stripe 仪表板中创建一个带有[基于使用量的计费模型](https://docs.stripe.com/billing/subscriptions/usage-based/implementation-guide)和[米](https://docs.stripe.com/billing/subscriptions/usage-based/recording-usage#configure-meter)的新产品。创建仪表后，存储关联的事件名称和仪表 ID，您将需要报告和检索使用情况。然后，使用`meteredPrice`方法将计量价格ID添加到客户订阅中：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $request->user()->newSubscription('default')
        ->meteredPrice('price_metered')
        ->create($request->paymentMethodId);

    // ...
});
```

您也可以通过[条纹结账](#checkout)开始计量订阅：

```php
$checkout = Auth::user()
    ->newSubscription('default', [])
    ->meteredPrice('price_metered')
    ->checkout();

return view('your-checkout-view', [
    'checkout' => $checkout,
]);
```

<a name="reporting-usage"></a>
#### 报告使用情况

当您的客户使用您的应用程序时，您将向 Stripe 报告他们的使用情况，以便可以准确地向他们计费。要报告计量事件的使用情况，您可以在`Billable`模型上使用`reportMeterEvent`方法：

```php
$user = User::find(1);

$user->reportMeterEvent('emails-sent');
```

默认情况下，计费周期中添加的“使用数量”为 1。或者，您可以传递特定数量的“使用量”以添加到客户在计费周期内的使用量：

```php
$user = User::find(1);

$user->reportMeterEvent('emails-sent', quantity: 15);
```

要检索仪表的客户事件摘要，您可以使用`Billable`实例的`meterEventSummaries`方法：

```php
$user = User::find(1);

$meterUsage = $user->meterEventSummaries($meterId);

$meterUsage->first()->aggregated_value; // 10
```

更多关于计价事件汇总的信息请参考Stripe的[仪表事件摘要对象文档](https://docs.stripe.com/api/billing/meter-event_summary/object)。

对于[列出所有仪表](https://docs.stripe.com/api/billing/meter/list)，可以使用`Billable`实例的`meters`方法：

```php
$user = User::find(1);

$user->meters();
```

<a name="subscription-taxes"></a>
### 订阅税

> [!NOTE]
> 您可以[使用 Stripe Tax 自动计算税金](#tax-configuration)来代替手动计算税率

要指定用户为订阅支付的税率，您应该在计费模型上实现`taxRates`方法并返回包含 Stripe 税率 ID 的数组。您可以在[你的 Stripe 仪表板](https://dashboard.stripe.com/test/tax-rates)中定义这些税率：

```php
/**
 * The tax rates that should apply to the customer's subscriptions.
 *
 * @return array<int, string>
 */
public function taxRates(): array
{
    return ['txr_id'];
}
```

`taxRates`方法使您能够按客户应用税率，这对于跨越多个国家/地区和税率的用户群可能会有所帮助。

如果您提供多种产品的订阅，您可以通过在计费模型上实施`priceTaxRates`方法来为每个价格定义不同的税率：

```php
/**
 * The tax rates that should apply to the customer's subscriptions.
 *
 * @return array<string, array<int, string>>
 */
public function priceTaxRates(): array
{
    return [
        'price_monthly' => ['txr_id'],
    ];
}
```

> [!WARNING]
> `taxRates`方式仅适用于订阅费。如果您使用Cashier进行“一次性”收费，则需要手动指定当时的税率。

<a name="syncing-tax-rates"></a>
#### 同步税率

当更改`taxRates`方法返回的硬编码税率 ID 时，用户任何现有订阅的税收设置将保持不变。如果您希望使用新的`taxRates`值更新现有订阅的税值，您应该在用户的订阅实例上调用`syncTaxRates`方法：

```php
$user->subscription('default')->syncTaxRates();
```

这还将同步具有多个产品的订阅的任何商品税率。如果您的应用程序提供多种产品的订阅，您应该确保您的计费模型实现`priceTaxRates`方法[上面讨论过](#subscription-taxes)。

<a name="tax-exemption"></a>
#### 免税

Cashier还提供`isNotTaxExempt`、`isTaxExempt`、`reverseChargeApplies`方法来判断客户是否免税。这些方法将调用 Stripe API 来确定客户的免税状态：

```php
use App\Models\User;

$user = User::find(1);

$user->isTaxExempt();
$user->isNotTaxExempt();
$user->reverseChargeApplies();
```

> [!WARNING]
> 这些方法也可用于任何`Laravel\Cashier\Invoice`对象。但是，当在`Invoice`对象上调用时，这些方法将在创建发票时确定豁免状态。

<a name="subscription-anchor-date"></a>
### 订阅锚定日期

默认情况下，计费周期锚是创建订阅的日期，或者如果使用试用期，则为试用结束日期。如果您想修改计费锚定日期，可以使用`anchorBillingCycleOn`方法：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $anchor = Carbon::parse('first day of next month');

    $request->user()->newSubscription('default', 'price_monthly')
        ->anchorBillingCycleOn($anchor->startOfDay())
        ->create($request->paymentMethodId);

    // ...
});
```

有关管理订阅计费周期的更多信息，请参阅[Stripe 计费周期文档](https://stripe.com/docs/billing/subscriptions/billing-cycle)

<a name="cancelling-subscriptions"></a>
### 取消订阅

如需取消订阅，请调用用户订阅的`cancel`方法：

```php
$user->subscription('default')->cancel();
```

当取消订阅时，Cashier会自动设置您的`subscriptions`数据库表中的`ends_at`列。此列用于了解`subscribed`方法何时开始返回`false`。

例如，如果客户在 3 月 1 日取消订阅，但订阅预计要到 3 月 5 日才结束，则`subscribed`方法将继续返回`true`，直到 3 月 5 日。这样做是因为通常允许用户继续使用应用程序，直到其计费周期结束。

您可以使用`onGracePeriod`方法判断用户是否已取消订阅但仍处于“宽限期”：

```php
if ($user->subscription('default')->onGracePeriod()) {
    // ...
}
```

如果您想立即取消订阅，请调用用户订阅的`cancelNow`方法：

```php
$user->subscription('default')->cancelNow();
```

如果您希望立即取消订阅并对任何剩余的未开票计量使用量或新的/待定的按比例分配发票项目开具发票，请在用户的订阅上调用`cancelNowAndInvoice`方法：

```php
$user->subscription('default')->cancelNowAndInvoice();
```

您还可以选择在特定时间取消订阅：

```php
$user->subscription('default')->cancelAt(
    now()->plus(days: 10)
);
```

最后，在删除关联的用户模型之前，您应该始终取消用户订阅：

```php
$user->subscription('default')->cancelNow();

$user->delete();
```

<a name="resuming-subscriptions"></a>
### 恢复订阅

如果客户取消了订阅，而您希望恢复订阅，您可以调用订阅的`resume`方法。客户必须仍在“宽限期”内才能恢复订阅：

```php
$user->subscription('default')->resume();
```

如果客户取消订阅，然后在订阅完全过期之前恢复该订阅，则不会立即向客户收取费用。相反，他们的订阅将被重新激活，并且将按照原始计费周期计费。

<a name="subscription-trials"></a>
## 订阅试用

<a name="with-payment-method-up-front"></a>
### 预先付款方式

如果您想为客户提供试用期，同时仍预先收集付款方式信息，则在创建订阅时应使用`trialDays`方法：

```php
use Illuminate\Http\Request;

Route::post('/user/subscribe', function (Request $request) {
    $request->user()->newSubscription('default', 'price_monthly')
        ->trialDays(10)
        ->create($request->paymentMethodId);

    // ...
});
```

此方法将在数据库内的订阅记录上设置试用期结束日期，并指示 Stripe 在该日期之后才开始向客户计费。当使用`trialDays`方式时，Cashier将覆盖Stripe中为价格配置的任何默认试用期。

> [!WARNING]
> 如果客户的订阅未在试用结束日期之前取消，他们将在试用期满后立即付费，因此您应确保将试用结束日期通知您的用户。

`trialUntil`方法允许您提供`DateTime`实例来指定试用期何时结束：

```php
use Illuminate\Support\Carbon;

$user->newSubscription('default', 'price_monthly')
    ->trialUntil(Carbon::now()->plus(days: 10))
    ->create($paymentMethod);
```

您可以使用用户实例的`onTrial`方法或订阅实例的`onTrial`方法来判断用户是否处于试用期内。下面的两个示例是等效的：

```php
if ($user->onTrial('default')) {
    // ...
}

if ($user->subscription('default')->onTrial()) {
    // ...
}
```

您可以使用`endTrial`方法立即结束订阅试用：

```php
$user->subscription('default')->endTrial();
```

要判断现有试用是否已过期，您可以使用`hasExpiredTrial`方法：

```php
if ($user->hasExpiredTrial('default')) {
    // ...
}

if ($user->subscription('default')->hasExpiredTrial()) {
    // ...
}
```

<a name="defining-trial-days-in-stripe-cashier"></a>
#### 在 Stripe 中定义试用日 / Cashier

您可以选择在 Stripe 仪表板中定义您的价格收到的试用天数，或者始终使用Cashier明确传递它们。如果您选择在 Stripe 中定义价格的试用天数，您应该注意，新订阅（包括过去订阅过的客户的新订阅）将始终收到试用期，除非您明确调用`skipTrial()`方法。

<a name="without-payment-method-up-front"></a>
### 没有预先付款方式

如果您想提供试用期而不预先收集用户的付款方式信息，您可以将用户记录中的`trial_ends_at`栏设置为您想要的试用结束日期。这通常在用户注册期间完成：

```php
use App\Models\User;

$user = User::create([
    // ...
    'trial_ends_at' => now()->plus(days: 10),
]);
```

> [!WARNING]
> 请务必在计费模型的类定义中为`trial_ends_at`属性添加[日期演员表](/docs/{{version}}/eloquent-mutators#date-casting)。

Cashier将此类试用称为“通用试用”，因为它不附加到任何现有订阅。如果当前日期未超过`trial_ends_at`的值，计费模型实例上的`onTrial`方法将返回`true`：

```php
if ($user->onTrial()) {
    // User is within their trial period...
}
```

一旦您准备好为用户创建实际订阅，您就可以像往常一样使用`newSubscription`方法：

```php
$user = User::find(1);

$user->newSubscription('default', 'price_monthly')->create($paymentMethod);
```

要检索用户的试用结束日期，可以使用`trialEndsAt`方法。如果用户正在试用，此方法将返回Carbon日期实例，如果没有试用，则返回`null`。如果您想获取除默认订阅之外的特定订阅的试用结束日期，您还可以传递可选的订阅类型参数：

```php
if ($user->onTrial()) {
    $trialEndsAt = $user->trialEndsAt('main');
}
```

如果您想具体了解用户处于“通用”试用期内并且尚未创建实际订阅，您也可以使用`onGenericTrial`方法：

```php
if ($user->onGenericTrial()) {
    // User is within their "generic" trial period...
}
```

<a name="extending-trials"></a>
### 延长试验

`extendTrial`方法允许您在创建订阅后延长订阅的试用期。如果试用期已过期并且客户已支付订阅费用，您仍然可以为他们提供延长试用期。试用期内所花费的时间将从客户的下一张发票中扣除：

```php
use App\Models\User;

$subscription = User::find(1)->subscription('default');

// End the trial 7 days from now...
$subscription->extendTrial(
    now()->plus(days: 7)
);

// Add an additional 5 days to the trial...
$subscription->extendTrial(
    $subscription->trial_ends_at->plus(days: 5)
);
```

<a name="handling-stripe-webhooks"></a>
## 处理 Stripe Webhooks

> [!NOTE]
> 您可以在本地开发过程中使用[Stripe CLI](https://stripe.com/docs/stripe-cli)来帮助测试webhooks。

Stripe 可以通过 Webhooks 向您的应用程序通知各种事件。默认情况下，指向Cashier的webhook控制器的路由会被Cashier服务提供商自动注册。该控制器将处理所有传入的 Webhook 请求。

默认情况下，Cashierwebhook 控制器将自动处理取消订阅失败次数过多（由您的 Stripe 设置定义）、客户更新、客户删除、订阅更新和付款方式更改；但是，我们很快就会发现，您可以扩展此控制器来处理您喜欢的任何 Stripe Webhook 事件。

为了确保您的应用程序可以处理 Stripe Webhook，请务必在 Stripe 控制面板中配置 Webhook URL。默认情况下，Cashier的webhook控制器响应`/stripe/webhook`的URL路径。您应在 Stripe 控制面板中启用的所有 Webhooks 的完整列表如下：

- `customer.subscription.created`
- `customer.subscription.updated`
- `customer.subscription.deleted`
- `customer.updated`
- `customer.deleted`
- `payment_method.automatically_updated`
- `invoice.payment_action_required`
- `invoice.payment_succeeded`

为了方便起见，Cashier包括`cashier:webhook` Artisan命令。该命令将在 Stripe 中创建一个 webhook，用于监听Cashier所需的所有事件：

```shell
php artisan cashier:webhook
```

默认情况下，创建的 webhook 将指向`APP_URL`环境变量和Cashier包含的`cashier.webhook`路由定义的 URL。如果您想使用不同的 URL，您可以在调用命令时提供`--url`选项：

```shell
php artisan cashier:webhook --url "https://example.com/stripe/webhook"
```

创建的 webhook 将使用与Cashier相同的 Stripe API 版本，该版本由您安装的`stripe/stripe-php`版本决定。如果您想使用不同的Stripe版本，您可以提供`--api-version`选项：

```shell
php artisan cashier:webhook --api-version="2019-12-03"
```

创建后，Webhook 将立即激活。如果您希望创建 webhook 但在准备好之前将其禁用，您可以在调用命令时提供`--disabled`选项：

```shell
php artisan cashier:webhook --disabled
```

> [!WARNING]
> 确保使用Cashier附带的[Webhook 签名验证](#verifying-webhook-signatures)中间件保护传入的 Stripe webhook 请求。

<a name="webhooks-csrf-protection"></a>
#### Webhooks 和CSRF保护

由于 Stripe webhook 需要绕过Laravel的[CSRF保护](/docs/{{version}}/csrf)，因此您应该确保Laravel不会尝试验证传入 Stripe webhook 的CSRF令牌。为此，您应该在应用程序的`bootstrap/app.php`文件中将`stripe/*`从CSRF保护中排除：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->preventRequestForgery(except: [
        'stripe/*',
    ]);
})
```

<a name="defining-webhook-event-handlers"></a>
### 定义 Webhook 事件处理函数

Cashier自动处理收费失败和其他常见 Stripe webhook 事件的订阅取消。但是，如果您想要处理其他 Webhook 事件，您可以通过监听Cashier调度的以下事件来实现：

- `Laravel\Cashier\Events\WebhookReceived`
- `Laravel\Cashier\Events\WebhookHandled`

这两个事件都包含 Stripe Webhook 的完整负载。例如，如果您希望处理`invoice.payment_succeeded`webhook，您可以注册一个[监听器](/docs/{{version}}/events#defining-listeners)来处理该事件：

```php
<?php

namespace App\Listeners;

use Laravel\Cashier\Events\WebhookReceived;

class StripeEventListener
{
    /**
     * Handle received Stripe webhooks.
     */
    public function handle(WebhookReceived $event): void
    {
        if ($event->payload['type'] === 'invoice.payment_succeeded') {
            // Handle the incoming event...
        }
    }
}
```

<a name="verifying-webhook-signatures"></a>
### 验证 Webhook 签名

为了保护您的网络钩子，您可以使用[Stripe 的 webhook 签名](https://stripe.com/docs/webhooks/signatures)。为了方便起见，Cashier自动包含一个中间件，用于验证传入的 Stripe webhook 请求是否有效。

要启用 webhook 验证，请确保在应用程序的`.env`文件中设置`STRIPE_WEBHOOK_SECRET`环境变量。可以从您的 Stripe 帐户仪表板检索网络钩子`secret`。

<a name="single-charges"></a>
## 单次收费

<a name="simple-charge"></a>
### 简单充电

如果您想使用付款方式标识符向客户一次性收费，您可以在计费模型实例上使用`charge`方法。如果您需要在处理一次性费用之前收集客户的付款详细信息，请参阅[单次费用的支付要素](#payment-element-for-single-charges)文档：

```php
use Illuminate\Http\Request;

Route::post('/purchase', function (Request $request) {
    $payment = $request->user()->charge(
        100, $request->paymentMethodId
    );

    // ...
});
```

`charge`方法接受一个数组作为其第三个参数，允许您将任何您想要的选项传递给底层的 Stripe Payment Intent 创建。有关创建付款意向时可用选项的更多信息，请参阅[条纹文档](https://stripe.com/docs/api/payment_intents/create)：

```php
$user->charge(100, $paymentMethod, [
    'custom_option' => $value,
]);
```

您也可以在没有底层客户或用户的情况下使用`charge`方法。为此，请在应用程序的计费模型的新实例上调用`charge`方法：

```php
use App\Models\User;

$payment = (new User)->charge(100, $paymentMethod);
```

`charge`方法如果充电失败会抛出异常。如果充值成功，该方法会返回`Laravel\Cashier\Payment`的实例：

```php
try {
    $payment = $user->charge(100, $paymentMethod);
} catch (Exception $e) {
    // ...
}
```

> [!WARNING]
> `charge`方法接受以您的应用程序使用的货币的最低分母表示的付款金额。例如，如果客户以美元付款，则应以美分指定金额。

<a name="charge-with-invoice"></a>
### 按发票收费

有时您可能需要一次性收费并向客户提供 PDF 发票。 `invoicePrice`方法可以让你做到这一点。例如，我们为客户开具五件新衬衫的发票：

```php
$user->invoicePrice('price_tshirt', 5);
```

发票将立即通过用户的默认付款方式收取。 `invoicePrice`方法还接受一个数组作为其第三个参数。该数组包含发票项目的计费选项。该方法接受的第四个参数也是一个数组，其中应包含发票本身的计费选项：

```php
$user->invoicePrice('price_tshirt', 5, [
    'discounts' => [
        ['coupon' => 'SUMMER21SALE']
    ],
], [
    'default_tax_rates' => ['txr_id'],
]);
```

与`invoicePrice`类似，您可以使用`tabPrice`方法为多个项目（每张发票最多 250 个项目）创建一次性费用，方法是将它们添加到客户的“选项卡”，然后向客户开具发票。例如，我们可以向客户开具五件衬衫和两个杯子的发票：

```php
$user->tabPrice('price_tshirt', 5);
$user->tabPrice('price_mug', 2);
$user->invoice();
```

或者，您可以使用`invoiceFor`方式对客户的默认付款方式进行“一次性”扣费：

```php
$user->invoiceFor('One Time Fee', 500);
```

虽然您可以使用`invoiceFor`方式，但建议您使用`invoicePrice`和`tabPrice`方式并预先设定价格。通过这样做，您将可以在 Stripe 仪表板中访问有关每个产品销售情况的更好的分析和数据。

> [!WARNING]
> `invoice`、`invoicePrice`和`invoiceFor`方法将创建一个 Stripe 发票，该发票将重试失败的计费尝试。如果您不希望发票重试失败的收费，则需要在第一次失败的收费后使用 Stripe API 关闭它们。

<a name="creating-payment-intents"></a>
### 创建付款意向

您可以通过在计费模型实例上调用`pay`方法来创建新的Stripe支付意图。调用此方法将创建一个封装在`Laravel\Cashier\Payment`实例中的支付意图：

```php
use Illuminate\Http\Request;

Route::post('/pay', function (Request $request) {
    $payment = $request->user()->pay(
        $request->get('amount')
    );

    return $payment->client_secret;
});
```

创建支付意图后，您可以将客户端密钥返回到应用程序的前端，以便用户可以在浏览器中完成支付。要了解有关使用 Stripe 支付意图构建整个支付流程的更多信息，请参阅[条纹文档](https://stripe.com/docs/payments/accept-a-payment?platform=web)。

使用`pay`方法时，客户将可以使用 Stripe 仪表板中启用的默认付款方式。或者，如果您只想允许使用某些特定的付款方式，您可以使用`payWith`方式：

```php
use Illuminate\Http\Request;

Route::post('/pay', function (Request $request) {
    $payment = $request->user()->payWith(
        $request->get('amount'), ['card', 'bancontact']
    );

    return $payment->client_secret;
});
```

> [!WARNING]
> `pay`和`payWith`方法接受以您的应用程序使用的货币的最低分母表示的付款金额。例如，如果客户以美元付款，则应以美分指定金额。

<a name="refunding-charges"></a>
### 退款费用

如果您需要退还Stripe付款，您可以使用`refund`方式。此方法接受 Stripe Payment Intent ID 作为其第一个参数：

```php
$payment = $user->charge(100, $paymentMethodId);

$user->refund($payment->id);
```

<a name="invoices"></a>
## 发票

<a name="retrieving-invoices"></a>
### 检索发票

您可以使用`invoices`方法轻松检索可计费模型的发票数组。 `invoices`方法返回`Laravel\Cashier\Invoice`个实例的集合：

```php
$invoices = $user->invoices();
```

如果您想在结果中包含待处理的发票，您可以使用`invoicesIncludingPending`方法：

```php
$invoices = $user->invoicesIncludingPending();
```

您可以使用`findInvoice`方法通过发票ID检索特定发票：

```php
$invoice = $user->findInvoice($invoiceId);
```

<a name="displaying-invoice-information"></a>
#### 显示发票信息

在为客户列出发票时，您可以使用发票的方法来显示相关的发票信息。例如，您可能希望在表中列出每张发票，以便用户轻松下载其中任何发票：

```blade
<table>
    @foreach ($invoices as $invoice)
        <tr>
            <td>{{ $invoice->date()->toFormattedDateString() }}</td>
            <td>{{ $invoice->total() }}</td>
            <td><a href="/user/invoice/{{ $invoice->id }}">Download</a></td>
        </tr>
    @endforeach
</table>
```

<a name="upcoming-invoices"></a>
### 即将开具的发票

要为客户检索即将开具的发票，您可以使用`upcomingInvoice`方法：

```php
$invoice = $user->upcomingInvoice();
```

同样，如果客户有多个订阅，您还可以检索特定订阅的即将开具的发票：

```php
$invoice = $user->subscription('default')->upcomingInvoice();
```

<a name="previewing-subscription-invoices"></a>
### 预览订阅发票

使用`previewInvoice`方法，您可以在更改价格之前预览发票。这将使您能够确定在进行给定价格更改时客户的发票是什么样子：

```php
$invoice = $user->subscription('default')->previewInvoice('price_yearly');
```

您可以将一系列价格传递给`previewInvoice`方法，以便预览具有多个新价格的发票：

```php
$invoice = $user->subscription('default')->previewInvoice(['price_yearly', 'price_metered']);
```

<a name="generating-invoice-pdfs"></a>
### 生成发票 PDF

在生成发票 PDF 之前，您应该使用Composer安装 Dompdf 库，这是Cashier的默认发票渲染器：

```shell
composer require dompdf/dompdf
```

在路由或控制器内，您可以使用`downloadInvoice`方法生成给定发票的 PDF 下载。此方法将自动生成下载发票所需的正确 HTTP 响应：

```php
use Illuminate\Http\Request;

Route::get('/user/invoice/{invoice}', function (Request $request, string $invoiceId) {
    return $request->user()->downloadInvoice($invoiceId);
});
```

默认情况下，发票上的所有数据均源自 Stripe 中存储的客户和发票数据。文件名基于您的`app.name`配置值。但是，您可以通过提供一个数组作为`downloadInvoice`方法的第二个参数来自定义其中一些数据。该数组允许您自定义信息，例如您的公司和产品详细信息：

```php
return $request->user()->downloadInvoice($invoiceId, [
    'vendor' => 'Your Company',
    'product' => 'Your Product',
    'street' => 'Main Str. 1',
    'location' => '2000 Antwerp, Belgium',
    'phone' => '+32 499 00 00 00',
    'email' => 'info@example.com',
    'url' => 'https://example.com',
    'vendorVat' => 'BE123456789',
]);
```

`downloadInvoice`方法还允许通过其第三个参数自定义文件名。该文件名会自动加上`.pdf`后缀：

```php
return $request->user()->downloadInvoice($invoiceId, [], 'my-invoice');
```

<a name="custom-invoice-render"></a>
#### 自定义发票渲染器

Cashier还可以使用自定义发票渲染器。默认情况下，Cashier使用`DompdfInvoiceRenderer`实现，它利用[多普夫德](https://github.com/dompdf/dompdf) PHP库生成Cashier的发票。但是，您可以通过实现`Laravel\Cashier\Contracts\InvoiceRenderer`接口来使用任何您想要的渲染器。例如，您可能希望使用对第三方 PDF 渲染服务的 API 调用来渲染发票 PDF：

```php
use Illuminate\Support\Facades\Http;
use Laravel\Cashier\Contracts\InvoiceRenderer;
use Laravel\Cashier\Invoice;

class ApiInvoiceRenderer implements InvoiceRenderer
{
    /**
     * Render the given invoice and return the raw PDF bytes.
     */
    public function render(Invoice $invoice, array $data = [], array $options = []): string
    {
        $html = $invoice->view($data)->render();

        return Http::get('https://example.com/html-to-pdf', ['html' => $html])->get()->body();
    }
}
```

一旦您实现了发票渲染器契约，您应该更新应用程序的`config/cashier.php`配置文件中的`cashier.invoices.renderer`配置值。该配置值应设置为自定义渲染器实现的类名称。

<a name="checkout"></a>
## 结账

CashierStripe还提供对[条纹结账](https://stripe.com/payments/checkout)的支持。 Stripe Checkout 通过提供预构建的托管支付页面，消除了实施自定义页面来接受付款的痛苦。

以下文档包含有关如何通过Cashier开始使用 Stripe Checkout 的信息。要了解有关 Stripe Checkout 的更多信息，您还应该考虑查看[Stripe 自己的 Checkout 文档](https://stripe.com/docs/payments/checkout)。

<a name="product-checkouts"></a>
### 产品结账

您可以在计费模型上使用`checkout`方法对在您的 Stripe 仪表板中创建的现有产品进行结帐。 `checkout`方法将启动一个新的 Stripe Checkout 会话。默认情况下，您需要传递 Stripe 价格 ID：

```php
use Illuminate\Http\Request;

Route::get('/product-checkout', function (Request $request) {
    return $request->user()->checkout('price_tshirt');
});
```

如果需要，您还可以指定产品数量：

```php
use Illuminate\Http\Request;

Route::get('/product-checkout', function (Request $request) {
    return $request->user()->checkout(['price_tshirt' => 15]);
});
```

当客户访问此路由时，他们将被重定向到 Stripe 的结账页面。默认情况下，当用户成功完成或取消购买时，他们将被重定向到您的`home`路由位置，但您可以使用`success_url`和`cancel_url`选项指定自定义回调 URL：

```php
use Illuminate\Http\Request;

Route::get('/product-checkout', function (Request $request) {
    return $request->user()->checkout(['price_tshirt' => 1], [
        'success_url' => route('your-success-route'),
        'cancel_url' => route('your-cancel-route'),
    ]);
});
```

定义`success_url`结帐选项时，您可以指示 Stripe 在调用您的 URL 时将结帐会话 ID 添加为查询字符串参数。为此，请将文字字符串`{CHECKOUT_SESSION_ID}`添加到查询字符串`success_url`中。 Stripe 会将此占位符替换为实际的结帐会话 ID：

```php
use Illuminate\Http\Request;
use Stripe\Checkout\Session;
use Stripe\Customer;

Route::get('/product-checkout', function (Request $request) {
    return $request->user()->checkout(['price_tshirt' => 1], [
        'success_url' => route('checkout-success').'?session_id={CHECKOUT_SESSION_ID}',
        'cancel_url' => route('checkout-cancel'),
    ]);
});

Route::get('/checkout-success', function (Request $request) {
    $checkoutSession = $request->user()->stripe()->checkout->sessions->retrieve($request->get('session_id'));

    return view('checkout.success', ['checkoutSession' => $checkoutSession]);
})->name('checkout-success');
```

<a name="checkout-promotion-codes"></a>
#### 优惠码

默认情况下，Stripe Checkout 不允许[用户可兑换优惠码](https://stripe.com/docs/billing/subscriptions/discounts/codes)。幸运的是，有一种简单的方法可以为您的结帐页面启用这些功能。为此，您可以调用`allowPromotionCodes`方法：

```php
use Illuminate\Http\Request;

Route::get('/product-checkout', function (Request $request) {
    return $request->user()
        ->allowPromotionCodes()
        ->checkout('price_tshirt');
});
```

<a name="single-charge-checkouts"></a>
### 单次收费结账

您还可以对尚未在 Stripe 仪表板中创建的临时产品执行简单的收费。为此，您可以在计费模型上使用`checkoutCharge`方法，并向其传递计费金额、产品名称和可选数量。当客户访问此路由时，他们将被重定向到 Stripe 的结帐页面：

```php
use Illuminate\Http\Request;

Route::get('/charge-checkout', function (Request $request) {
    return $request->user()->checkoutCharge(1200, 'T-Shirt', 5);
});
```

> [!WARNING]
> 当使用`checkoutCharge`方法时，Stripe将始终在您的Stripe仪表板中创建新产品和价格。因此，我们建议您在 Stripe 仪表板中预先创建产品并使用`checkout`方法。

<a name="subscription-checkouts"></a>
### 订阅结账

> [!WARNING]
> 使用 Stripe Checkout 进行订阅需要您在 Stripe 仪表板中启用`customer.subscription.created` webhook。此 Webhook 将在您的数据库中创建订阅记录并存储所有相关的订阅项目。

您还可以使用 Stripe Checkout 发起订阅。使用Cashier的订阅构建器方法定义您的订阅后，您可以调用`checkout `方法。当客户访问此路由时，他们将被重定向到 Stripe 的结帐页面：

```php
use Illuminate\Http\Request;

Route::get('/subscription-checkout', function (Request $request) {
    return $request->user()
        ->newSubscription('default', 'price_monthly')
        ->checkout();
});
```

就像产品结帐一样，您可以自定义成功和取消 URL：

```php
use Illuminate\Http\Request;

Route::get('/subscription-checkout', function (Request $request) {
    return $request->user()
        ->newSubscription('default', 'price_monthly')
        ->checkout([
            'success_url' => route('your-success-route'),
            'cancel_url' => route('your-cancel-route'),
        ]);
});
```

当然，您还可以启用优惠码以进行订阅结帐：

```php
use Illuminate\Http\Request;

Route::get('/subscription-checkout', function (Request $request) {
    return $request->user()
        ->newSubscription('default', 'price_monthly')
        ->allowPromotionCodes()
        ->checkout();
});
```

> [!WARNING]
> 遗憾的是，在开始订阅时，Stripe Checkout 并不支持所有订阅计费选项。在订阅构建器上使用`anchorBillingCycleOn`方法、设置按比例分配行为或设置付款行为在 Stripe Checkout 会话期间不会产生任何影响。请参考[Stripe Checkout Session API 文档](https://stripe.com/docs/api/checkout/sessions/create)查看哪些参数可用。

<a name="stripe-checkout-trial-periods"></a>
#### Stripe 结账和试用期

当然，您可以在构建将使用 Stripe Checkout 完成的订阅时定义试用期：

```php
$checkout = Auth::user()->newSubscription('default', 'price_monthly')
    ->trialDays(3)
    ->checkout();
```

但是，试用期必须至少为 48 小时，这是 Stripe Checkout 支持的最短试用时间。

<a name="stripe-checkout-subscriptions-and-webhooks"></a>
#### 订阅和 Webhook

请记住，Stripe 和Cashier通过 Webhook 更新订阅状态，因此当客户输入付款信息后返回应用程序时，订阅可能尚未激活。为了处理这种情况，您可能希望显示一条消息，通知用户他们的付款或订阅正在等待处理。

<a name="collecting-tax-ids"></a>
### 收集税号

Checkout 还支持收集客户的税号。要在结账会话中启用此功能，请在创建会话时调用`collectTaxIds`方法：

```php
$checkout = $user->collectTaxIds()->checkout('price_tshirt');
```

调用此方法时，客户将可以使用一个新的复选框，使他们能够表明他们是否作为公司进行购买。如果是这样，他们将有机会提供其税号。

> [!NOTE]
> 如果您已经在应用程序的服务提供者中配置了[自动征税](#tax-configuration)，那么该功能将自动启用，无需调用`collectTaxIds`方法。

<a name="guest-checkouts"></a>
### 宾客结账

使用`Checkout::guest`方法，您可以为您的应用程序中没有“帐户”的访客启动结帐会话：

```php
use Illuminate\Http\Request;
use Laravel\Cashier\Checkout;

Route::get('/product-checkout', function (Request $request) {
    return Checkout::guest()->create('price_tshirt', [
        'success_url' => route('your-success-route'),
        'cancel_url' => route('your-cancel-route'),
    ]);
});
```

与为现有用户创建结账会话类似，您可以利用`Laravel\Cashier\CheckoutBuilder`实例上可用的其他方法来自定义访客结账会话：

```php
use Illuminate\Http\Request;
use Laravel\Cashier\Checkout;

Route::get('/product-checkout', function (Request $request) {
    return Checkout::guest()
        ->withPromotionCode('promo-code')
        ->create('price_tshirt', [
            'success_url' => route('your-success-route'),
            'cancel_url' => route('your-cancel-route'),
        ]);
});
```

客人结账完成后，Stripe 可以调度`checkout.session.completed`webhook 事件，因此请确保[配置您的 Stripe webhook](https://dashboard.stripe.com/webhooks)将此事件实际发送到您的应用程序。在 Stripe 仪表板中启用 Webhook 后，您可以[用Cashier处理webhook](#handling-stripe-webhooks)。 Webhook 有效负载中包含的对象将是您可以检查的[结账对象](https://stripe.com/docs/api/checkout/sessions/object)，以便履行客户的订单。

<a name="handling-failed-payments"></a>
## 处理付款失败

有时，订阅付款或单笔费用可能会失败。当这种情况发生时，Cashier将抛出`Laravel\Cashier\Exceptions\IncompletePayment`异常，通知您发生了这种情况。捕获此异常后，您有两种如何继续的选择。

首先，您可以将您的客户重定向到Cashier中包含的专用付款确认页面。此页面已具有通过Cashier的服务提供商注册的关联命名路由。因此，您可以捕获`IncompletePayment`异常并将用户重定向到付款确认页面：

```php
use Laravel\Cashier\Exceptions\IncompletePayment;

try {
    $subscription = $user->newSubscription('default', 'price_monthly')
        ->create($paymentMethod);
} catch (IncompletePayment $exception) {
    return redirect()->route(
        'cashier.payment',
        [$exception->payment->id, 'redirect' => route('home')]
    );
}
```

在付款确认页面上，系统将提示客户再次输入信用卡信息并执行 Stripe 要求的任何其他操作，例如“3D 安全”确认。确认付款后，用户将被重定向到上面指定的`redirect`参数提供的URL。重定向后，`message`（字符串）和`success`（整数）查询字符串变量将添加到 URL 中。支付页面目前支持以下支付方式类型：

<div class="content-list" markdown="1">

- 信用卡
- 支付宝
- 联系银行
- BECS 直接借记
- EPS
- 吉罗支付
- 爱迪尔
- SEPA 直接借记

</div>

或者，您可以允许 Stripe 为您处理付款确认。在这种情况下，您可以在 Stripe 仪表板中选择[设置 Stripe 的自动计费电子邮件](https://dashboard.stripe.com/account/billing/automatic)，而不是重定向到付款确认页面。但是，如果发现`IncompletePayment`异常，您仍然应该通知用户他们将收到一封包含进一步付款确认说明的电子邮件。

对于使用`Billable`trait的模型，以下方法可能会引发支付异常：`charge`、`invoiceFor`和`invoice`。在与订阅交互时，`SubscriptionBuilder`上的`create`方法，以及`Subscription`和`SubscriptionItem`模型上的`incrementAndInvoice`和`swapAndInvoice`方法可能会抛出支付不完整的异常。

确定现有订阅是否有未完成的付款可以使用计费模型或订阅实例上的`hasIncompletePayment`方法来完成：

```php
if ($user->hasIncompletePayment('default')) {
    // ...
}

if ($user->subscription('default')->hasIncompletePayment()) {
    // ...
}
```

您可以通过检查异常实例上的`payment`属性来得出未完成付款的具体状态：

```php
use Laravel\Cashier\Exceptions\IncompletePayment;

try {
    $user->charge(1000, 'pm_card_threeDSecure2Required');
} catch (IncompletePayment $exception) {
    // Get the payment intent status...
    $exception->payment->status;

    // Check specific conditions...
    if ($exception->payment->requiresPaymentMethod()) {
        // ...
    } elseif ($exception->payment->requiresConfirmation()) {
        // ...
    }
}
```

<a name="confirming-payments"></a>
### 确认付款

某些付款方式需要额外的数据才能确认付款。例如，SEPA 付款方式在付款过程中需要额外的“授权”数据。您可以使用`withPaymentConfirmationOptions`方法将此数据提供给Cashier：

```php
$subscription->withPaymentConfirmationOptions([
    'mandate_data' => '...',
])->swap('price_xxx');
```

您可以查阅[Stripe API 文档](https://stripe.com/docs/api/payment_intents/confirm)来查看确认付款时接受的所有选项。

<a name="strong-customer-authentication"></a>
## 强大的客户认证

如果您的企业或您的客户之一位于欧洲，您将需要遵守欧盟的强客户认证 (SCA) 法规。这些法规由欧盟于 2019 年 9 月实施，旨在防止支付欺诈。幸运的是，Stripe 和Cashier已经准备好构建符合 SCA 的应用程序。

> [!NOTE]
> 在开始之前，请回顾一下[Stripe 关于 PSD2 和 SCA 的指南](https://stripe.com/guides/strong-customer-authentication)及其[有关新 SCA API 的文档](https://stripe.com/docs/strong-customer-authentication)。

<a name="payments-requiring-additional-confirmation"></a>
### 需要额外确认的付款

SCA 法规通常需要额外验证才能确认和处理付款。当这种情况发生时，Cashier会抛出`Laravel\Cashier\Exceptions\IncompletePayment`异常，通知您需要额外的验证。关于如何处理这些异常的更多信息可以在[处理失败的付款](#handling-failed-payments)的文档中找到。

Stripe 或Cashier呈现的付款确认屏幕可以根据特定银行或发卡机构的付款流程进行定制，并且可以包括额外的卡确认、临时小额费用、单独的设备身份验证或其他形式的验证。

<a name="incomplete-and-past-due-state"></a>
#### 不完整和逾期状态

当付款需要额外确认时，订阅将保持`incomplete`或`past_due`状态，如其`stripe_status`数据库栏所示。 Cashier一旦付款确认完成，并且 Stripe 通过 webhook 通知您的申请已完成，将自动激活客户的订阅。

关于`incomplete`和`past_due`状态的更多信息，请参阅[我们关于这些州的附加文件](#incomplete-and-past-due-status)。

<a name="off-session-payment-notifications"></a>
### 场外付款通知

由于 SCA 法规要求客户偶尔验证其付款详细信息，即使他们的订阅处于活动状态，因此Cashier可以在需要非会话付款确认时向客户发送通知。例如，当订阅续订时，可能会发生这种情况。 Cashier的支付通知可以通过将`CASHIER_PAYMENT_NOTIFICATION`环境变量设置为通知类来启用。默认情况下，此通知处于禁用状态。当然，Cashier包括一个您可以用于此目的的通知类，但如果需要，您可以自由提供您自己的通知类：

```ini
CASHIER_PAYMENT_NOTIFICATION=Laravel\Cashier\Notifications\ConfirmPayment
```

为了确保发送会话外付款确认通知，请验证您的应用程序的[Stripe webhook 已配置](#handling-stripe-webhooks)和`invoice.payment_action_required`Webhook 在您的 Stripe 仪表板中启用。另外，你的`Billable`模型也应该使用Laravel的`Illuminate\Notifications\Notifiable`trait。

> [!WARNING]
> 即使客户手动进行需要额外确认的付款，也会发送通知。不幸的是，Stripe 无法知道付款是手动完成还是“会话外”完成。但是，如果客户在确认付款后访问付款页面，只会看到“付款成功”消息。客户不会因意外两次确认同一付款而产生意外的第二次费用。

<a name="stripe-sdk"></a>
## 条纹SDK

Cashier的许多对象都是 Stripe SDK 对象的包装器。如果您想直接与Stripe对象交互，您可以使用`asStripe`方法方便地检索它们：

```php
$stripeSubscription = $subscription->asStripeSubscription();

$stripeSubscription->application_fee_percent = 5;

$stripeSubscription->save();
```

您也可以使用`updateStripeSubscription`方法直接更新Stripe订阅：

```php
$subscription->updateStripeSubscription(['application_fee_percent' => 5]);
```

如果您想直接使用`Stripe\StripeClient`客户端，可以调用`Cashier`类的`stripe`方法。例如，您可以使用此方法访问`StripeClient`实例并从您的 Stripe 帐户中检索价格列表：

```php
use Laravel\Cashier\Cashier;

$prices = Cashier::stripe()->prices->all();
```

<a name="testing"></a>
## 测试

当测试使用Cashier的应用程序时，您可以模拟对Stripe API的实际HTTP请求；然而，这需要您部分地重新实现Cashier自己的行为。因此，我们建议您允许测试使用实际的 Stripe API。虽然速度较慢，但它使您更有信心您的应用程序按预期工作，并且任何缓慢的测试都可以放置在其自己的Pest/PHPUnit测试组中。

测试时，请记住Cashier本身已经有一个很棒的测试套件，因此您应该只专注于测试自己应用程序的订阅和支付流程，而不是每个底层的Cashier行为。

首先，将 Stripe 密钥的**测试**版本添加到您的`phpunit.xml`文件中：

```xml
<env name="STRIPE_SECRET" value="sk_test_<your-key>"/>
```

现在，每当您在测试时与Cashier交互时，它都会向您的 Stripe 测试环境发送实际的 API 请求。为了方便起见，您应该在您的 Stripe 测试帐户中预先填写您在测试期间可能使用的订阅/价格。

> [!NOTE]
> 为了测试各种计费场景，例如信用卡被拒绝和失败，您可以使用Stripe提供的广泛的[测试卡号和令牌](https://stripe.com/docs/testing)。
