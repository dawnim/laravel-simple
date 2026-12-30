# 契约

- [简介](#introduction)
    - [契约与门面](#contracts-vs-facades)
- [何时使用契约](#when-to-use-contracts)
- [如何使用契约](#how-to-use-contracts)
- [契约参考](#contract-reference)

<a name="introduction"></a>
## 简介

Laravel的“契约”是一组接口，定义了框架提供的核心服务。例如，`Illuminate\Contracts\Queue\Queue`契约定义了队列任务所需的方法，而`Illuminate\Contracts\Mail\Mailer`契约定义了发送电子邮件所需的方法。

每个契约都有框架提供的相应实现。例如，Laravel提供了具有各种驱动程序的队列实现，以及由[Symfony 邮寄者](https://symfony.com/doc/current/mailer.html)驱动的邮件程序实现。

所有Laravel契约都位于[他们自己的 GitHub 存储库](https://github.com/illuminate/contracts)中。这为所有可用契约以及在构建与Laravel服务交互的包时可以使用的单个解耦包提供了快速参考点。

<a name="contracts-vs-facades"></a>
### 契约与门面

Laravel的[外墙](/docs/{{version}}/facades)和辅助函数提供了一种使用Laravel服务的简单方法，无需键入提示并解析服务容器之外的契约。在大多数情况下，每个门面都有一个等效的契约。

与门面不同，门面不需要您在类的构造函数中要求它们，而契约允许您为类定义显式依赖项。一些开发人员更喜欢以这种方式显式定义其依赖项，因此更喜欢使用契约，而其他开发人员则享受门面的便利。 **一般来说，大多数应用程序在开发过程中都可以毫无问题地使用门面。**

<a name="when-to-use-contracts"></a>
## 何时使用契约

使用契约还是门面的决定取决于个人品味和开发团队的品味。契约和门面都可以用来创建健壮的、经过充分测试的Laravel应用程序。契约和门面并不相互排斥。应用程序的某些部分可能使用门面，而其他部分则依赖于契约。只要您专注于班级的职责，您就会注意到使用契约和门面之间的实际差异很少。

一般来说，大多数应用程序在开发过程中都可以毫无问题地使用门面。如果您正在构建与多个PHP框架集成的包，您可能希望使用`illuminate/contracts`包来定义与Laravel的服务的集成，而不需要在包的`composer.json`文件中要求Laravel的具体实现。

<a name="how-to-use-contracts"></a>
## 如何使用契约

那么，如何实现契约呢？其实很简单。

Laravel中的许多类型的类都是通过[服务容器](/docs/{{version}}/container)来解析的，包括控制器、事件监听器、中间件、队列任务，甚至路由闭包。因此，要获得契约的实现，您只需在正在解析的类的构造函数中“类型提示”接口即可。

例如，看一下这个事件监听器：

```php
<?php

namespace App\Listeners;

use App\Events\OrderWasPlaced;
use App\Models\User;
use Illuminate\Contracts\Redis\Factory;

class CacheOrderInformation
{
    /**
     * Create the event listener.
     */
    public function __construct(
        protected Factory $redis,
    ) {}

    /**
     * Handle the event.
     */
    public function handle(OrderWasPlaced $event): void
    {
        // ...
    }
}
```

当事件监听器被解析时，服务容器将读取类的构造函数上的类型提示，并注入适当的值。要了解更多有关在服务容器中注册事物的信息，请查看[它的文档](/docs/{{version}}/container)。

<a name="contract-reference"></a>
## 契约参考

此表提供了所有Laravel契约及其等效门面的快速参考：

<div class="overflow-auto">

| 契约 | 参考文献 |
| --- | --- |
| [照亮\契约\身份验证\访问\可授权](https://github.com/illuminate/contracts/blob/{{version}}/Auth/Access/Authorizable.php) | &nbsp; |
| [照亮\契约\身份验证\访问\门](https://github.com/illuminate/contracts/blob/{{version}}/Auth/Access/Gate.php) | `Gate` |
| [照亮\契约\验证\可验证](https://github.com/illuminate/contracts/blob/{{version}}/Auth/Authenticatable.php) | &nbsp; |
| [Illuminate\Contracts\Auth\CanResetPassword](https://github.com/illuminate/contracts/blob/{{version}}/Auth/CanResetPassword.php) | &nbsp; |
| [照亮\契约\验证\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Auth/Factory.php) | `Auth` |
| [照亮\契约\验证\守卫](https://github.com/illuminate/contracts/blob/{{version}}/Auth/Guard.php) | `Auth::guard()` |
| [Illuminate\Contracts\Auth\PasswordBroker](https://github.com/illuminate/contracts/blob/{{version}}/Auth/PasswordBroker.php) | `Password::broker()` |
| [Illuminate\Contracts\Auth\PasswordBrokerFactory](https://github.com/illuminate/contracts/blob/{{version}}/Auth/PasswordBrokerFactory.php) | `Password` |
| [照亮\契约\身份验证\StatefulGuard](https://github.com/illuminate/contracts/blob/{{version}}/Auth/StatefulGuard.php) | &nbsp; |
| [Illuminate\Contracts\Auth\SupportsBasicAuth](https://github.com/illuminate/contracts/blob/{{version}}/Auth/SupportsBasicAuth.php) | &nbsp; |
| [Illuminate\Contracts\Auth\UserProvider](https://github.com/illuminate/contracts/blob/{{version}}/Auth/UserProvider.php) | &nbsp; |
| [照亮\契约\广播\广播者](https://github.com/illuminate/contracts/blob/{{version}}/Broadcasting/Broadcaster.php) | `Broadcast::connection()` |
| [照亮\契约\广播\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Broadcasting/Factory.php) | `Broadcast` |
| [照亮\契约\广播\ShouldBroadcast](https://github.com/illuminate/contracts/blob/{{version}}/Broadcasting/ShouldBroadcast.php) | &nbsp; |
| [照亮\契约\广播\ShouldBroadcastNow](https://github.com/illuminate/contracts/blob/{{version}}/Broadcasting/ShouldBroadcastNow.php) | &nbsp; |
| [照亮\契约\巴士\调度员](https://github.com/illuminate/contracts/blob/{{version}}/Bus/Dispatcher.php) | `Bus` |
| [Illuminate\Contracts\Bus\QueueingDispatcher](https://github.com/illuminate/contracts/blob/{{version}}/Bus/QueueingDispatcher.php) | `Bus::dispatchToQueue()` |
| [照亮\契约\缓存\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Cache/Factory.php) | `Cache` |
| [照亮\契约\缓存\锁定](https://github.com/illuminate/contracts/blob/{{version}}/Cache/Lock.php) | &nbsp; |
| [照亮\契约\缓存\LockProvider](https://github.com/illuminate/contracts/blob/{{version}}/Cache/LockProvider.php) | &nbsp; |
| [照亮\契约\缓存\存储库](https://github.com/illuminate/contracts/blob/{{version}}/Cache/Repository.php) | `Cache::driver()` |
| [照亮\契约\缓存\存储](https://github.com/illuminate/contracts/blob/{{version}}/Cache/Store.php) | &nbsp; |
| [Illuminate\Contracts\Config\Repository](https://github.com/illuminate/contracts/blob/{{version}}/Config/Repository.php) | `Config` |
| [照亮\契约\控制台\应用程序](https://github.com/illuminate/contracts/blob/{{version}}/Console/Application.php) | &nbsp; |
| [照亮\契约\控制台\内核](https://github.com/illuminate/contracts/blob/{{version}}/Console/Kernel.php) | `Artisan` |
| [照亮\契约\容器\容器](https://github.com/illuminate/contracts/blob/{{version}}/Container/Container.php) | `App` |
| [照亮\契约\Cookie\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Cookie/Factory.php) | `Cookie` |
| [Illuminate\Contracts\Cookie\QueueingFactory](https://github.com/illuminate/contracts/blob/{{version}}/Cookie/QueueingFactory.php) | `Cookie::queue()` |
| [照亮\契约\数据库\模型标识符](https://github.com/illuminate/contracts/blob/{{version}}/Database/ModelIdentifier.php) | &nbsp; |
| [照亮\契约\调试\异常处理函数](https://github.com/illuminate/contracts/blob/{{version}}/Debug/ExceptionHandler.php) | &nbsp; |
| [照亮\契约\加密\加密器](https://github.com/illuminate/contracts/blob/{{version}}/Encryption/Encrypter.php) | `Crypt` |
| [Illuminate\Contracts\Events\Dispatcher](https://github.com/illuminate/contracts/blob/{{version}}/Events/Dispatcher.php) | `Event` |
| [照亮\契约\文件系统\云](https://github.com/illuminate/contracts/blob/{{version}}/Filesystem/Cloud.php) | `Storage::cloud()` |
| [照亮\契约\文件系统\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Filesystem/Factory.php) | `Storage` |
| [照亮\契约\文件系统\文件系统](https://github.com/illuminate/contracts/blob/{{version}}/Filesystem/Filesystem.php) | `Storage::disk()` |
| [Illuminate\Contracts\Foundation\Application](https://github.com/illuminate/contracts/blob/{{version}}/Foundation/Application.php) | `App` |
| [Illuminate\Contracts\Hashing\Hasher](https://github.com/illuminate/contracts/blob/{{version}}/Hashing/Hasher.php) | `Hash` |
| [Illuminate\Contracts\Http\Kernel](https://github.com/illuminate/contracts/blob/{{version}}/Http/Kernel.php) | &nbsp; |
| [照明\契约\邮件\可邮寄](https://github.com/illuminate/contracts/blob/{{version}}/Mail/Mailable.php) | &nbsp; |
| [照亮\契约\邮件\邮件程序](https://github.com/illuminate/contracts/blob/{{version}}/Mail/Mailer.php) | `Mail` |
| [照亮\契约\邮件\邮件队列](https://github.com/illuminate/contracts/blob/{{version}}/Mail/MailQueue.php) | `Mail::queue()` |
| [照亮\契约\通知\调度程序](https://github.com/illuminate/contracts/blob/{{version}}/Notifications/Dispatcher.php) | `Notification`|
| [Illuminate\契约\通知\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Notifications/Factory.php) | `Notification` |
| [Illuminate\Contracts\Pagination\LengthAwarePaginator](https://github.com/illuminate/contracts/blob/{{version}}/Pagination/LengthAwarePaginator.php) | &nbsp; |
| [照明\契约\分页\分页器](https://github.com/illuminate/contracts/blob/{{version}}/Pagination/Paginator.php) | &nbsp; |
| [照亮\契约\管道\集线器](https://github.com/illuminate/contracts/blob/{{version}}/Pipeline/Hub.php) | &nbsp; |
| [照明\契约\管道\管道](https://github.com/illuminate/contracts/blob/{{version}}/Pipeline/Pipeline.php) | `Pipeline` |
| [照亮\契约\队列\EntityResolver](https://github.com/illuminate/contracts/blob/{{version}}/Queue/EntityResolver.php) | &nbsp; |
| [照亮\契约\队列\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Queue/Factory.php) | `Queue` |
| [照亮\契约\队列\任务](https://github.com/illuminate/contracts/blob/{{version}}/Queue/Job.php) | &nbsp; |
| [照亮\契约\队列\监视器](https://github.com/illuminate/contracts/blob/{{version}}/Queue/Monitor.php) | `Queue` |
| [照亮\契约\队列\队列](https://github.com/illuminate/contracts/blob/{{version}}/Queue/Queue.php) | `Queue::connection()` |
| [照亮\契约\队列\QueueableCollection](https://github.com/illuminate/contracts/blob/{{version}}/Queue/QueueableCollection.php) | &nbsp; |
| [照亮\契约\队列\QueueableEntity](https://github.com/illuminate/contracts/blob/{{version}}/Queue/QueueableEntity.php) | &nbsp; |
| [照亮\契约\队列\ShouldQueue](https://github.com/illuminate/contracts/blob/{{version}}/Queue/ShouldQueue.php) | &nbsp; |
| [Illuminate\Contracts\Redis\Factory](https://github.com/illuminate/contracts/blob/{{version}}/Redis/Factory.php) | `Redis` |
| [Illuminate\Contracts\Routing\BindingRegistrar](https://github.com/illuminate/contracts/blob/{{version}}/Routing/BindingRegistrar.php) | `Route` |
| [Illuminate\Contracts\Routing\Registrar](https://github.com/illuminate/contracts/blob/{{version}}/Routing/Registrar.php) | `Route` |
| [Illuminate\Contracts\Routing\ResponseFactory](https://github.com/illuminate/contracts/blob/{{version}}/Routing/ResponseFactory.php) | `Response` |
| [Illuminate\Contracts\Routing\UrlGenerator](https://github.com/illuminate/contracts/blob/{{version}}/Routing/UrlGenerator.php) | `URL` |
| [照亮\契约\路由\UrlRoutable](https://github.com/illuminate/contracts/blob/{{version}}/Routing/UrlRoutable.php) | &nbsp; |
| [照亮\契约\会话\会话](https://github.com/illuminate/contracts/blob/{{version}}/Session/Session.php) | `Session::driver()` |
| [照明\契约\支持\Arrayable](https://github.com/illuminate/contracts/blob/{{version}}/Support/Arrayable.php) | &nbsp; |
| [Illuminate\契约\支持\Htmlable](https://github.com/illuminate/contracts/blob/{{version}}/Support/Htmlable.php) | &nbsp; |
| [照亮\契约\支持\Jsonable](https://github.com/illuminate/contracts/blob/{{version}}/Support/Jsonable.php) | &nbsp; |
| [照亮\契约\支持\MessageBag](https://github.com/illuminate/contracts/blob/{{version}}/Support/MessageBag.php) | &nbsp; |
| [照亮\契约\支持\消息提供者](https://github.com/illuminate/contracts/blob/{{version}}/Support/MessageProvider.php) | &nbsp; |
| [照明\契约\支持\可渲染](https://github.com/illuminate/contracts/blob/{{version}}/Support/Renderable.php) | &nbsp; |
| [Illuminate\契约\支持\负责人](https://github.com/illuminate/contracts/blob/{{version}}/Support/Responsable.php) | &nbsp; |
| [Illuminate\Contracts\Translation\Loader](https://github.com/illuminate/contracts/blob/{{version}}/Translation/Loader.php) | &nbsp; |
| [Illuminate\契约\翻译\翻译者](https://github.com/illuminate/contracts/blob/{{version}}/Translation/Translator.php) | `Lang` |
| [照亮\契约\验证\工厂](https://github.com/illuminate/contracts/blob/{{version}}/Validation/Factory.php) | `Validator` |
| [照亮\契约\验证\ValidatesWhenResolved](https://github.com/illuminate/contracts/blob/{{version}}/Validation/ValidatesWhenResolved.php) | &nbsp; |
| [照亮\契约\验证\验证规则](https://github.com/illuminate/contracts/blob/{{version}}/Validation/ValidationRule.php) | &nbsp; |
| [照亮\契约\验证\验证器](https://github.com/illuminate/contracts/blob/{{version}}/Validation/Validator.php) | `Validator::make()` |
| [照明\契约\视图\引擎](https://github.com/illuminate/contracts/blob/{{version}}/View/Engine.php) | &nbsp; |
| [照亮\契约\视图\工厂](https://github.com/illuminate/contracts/blob/{{version}}/View/Factory.php) | `View` |
| [照明\契约\视图\视图](https://github.com/illuminate/contracts/blob/{{version}}/View/View.php) | `View::make()` |

</div>
