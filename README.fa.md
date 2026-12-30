<p align="center">
  <img src="./assets/readme/hero.webp" width="100%" alt="‏Claude Switcher در حال کار: با زدن روی یک حساب دیگر، پنجره به رنگ آن حساب درمی‌آید؛ بعد یک گفتگو به آن حساب کپی می‌شود و پیام آن دکمه‌ی Undo دارد">
</p>

<h1 align="center">Claude Switcher</h1>

<p align="center" dir="rtl">
  همه‌ی حساب‌های Claude Desktop در یک پنجره‌ی کوچک.<br>
  با یک کلیک حساب را عوض کنید، گفتگوها را همراه ببرید و ببینید از سقف مصرف هر حساب چقدر مانده است.
</p>

<p align="center">
  <a href="https://github.com/nyxon-tech/claude-switcher/releases/latest"><img src="https://img.shields.io/github/v/release/nyxon-tech/claude-switcher?style=flat-square&color=a8b2ff&labelColor=303345&label=release" alt="آخرین نسخه"></a>
  <a href="https://github.com/nyxon-tech/claude-switcher/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/nyxon-tech/claude-switcher/ci.yml?branch=main&style=flat-square&color=a8b2ff&labelColor=303345&label=tests" alt="تست‌ها"></a>
  <img src="https://img.shields.io/badge/Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-a8b2ff?style=flat-square&labelColor=303345" alt="ویندوز، macOS و لینوکس">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-a8b2ff?style=flat-square&labelColor=303345" alt="مجوز MIT"></a>
</p>

<p align="center">
  <a href="./README.md">English</a> &nbsp;·&nbsp; <b>فارسی</b>
</p>

<p align="center" dir="rtl">
  <a href="#نصب">نصب</a> &nbsp;·&nbsp;
  <a href="#پنجره">پنجره</a> &nbsp;·&nbsp;
  <a href="#داخل-خود-claude">داخل خود Claude</a> &nbsp;·&nbsp;
  <a href="#در-ترمینال">ترمینال</a> &nbsp;·&nbsp;
  <a href="#طرز-کار">طرز کار</a>
</p>

<div dir="rtl">

برنامه‌ی Claude Desktop هر بار فقط به یک حساب وارد است. برای عوض کردن حساب باید خارج شوید و دوباره وارد شوید. هر حساب هم سایدبار Code خودش را دارد؛ برای همین گفتگوهایی که یک دقیقه پیش داشتید انگار ناپدید می‌شوند.

ابزار **Claude Switcher** ورود هر حساب را نگه می‌دارد و در چند ثانیه بین آن‌ها جابه‌جا می‌شود. گفتگوهای Code همه‌ی حساب‌ها در یک فهرست است و هر کدام را می‌توانید به حسابی ببرید که لازم دارید. هر تغییری در گفتگوها قابل برگشت است. همه‌ی کار روی کامپیوتر خودتان و با فایل‌هایی انجام می‌شود که از قبل همان‌جا هستند.

## نصب

**ویندوز** (در PowerShell)

</div>

```powershell
irm https://raw.githubusercontent.com/nyxon-tech/claude-switcher/main/install.ps1 | iex
```

<div dir="rtl">

**مک و لینوکس**

</div>

```sh
curl -fsSL https://raw.githubusercontent.com/nyxon-tech/claude-switcher/main/install.sh | sh
```

<div dir="rtl">

بعد **Claude Switcher** را از منوی Start باز کنید، یا در مک از پوشه‌ی Applications داخل پوشه‌ی خانه‌ی خودتان. در ترمینال اسمش <code dir="ltr">claude-switcher</code> است.

این دستورها آخرین نسخه را می‌گیرند، آن را با چک‌سام SHA-256 مقایسه می‌کنند و فقط برای کاربر فعلی و بدون دسترسی ادمین نصب می‌کنند. پنجره روی ویندوز و مک‌های Apple silicon (از macOS 15 به بعد) کار می‌کند. برنامه‌ی ترمینال روی همین‌ها، مک‌های Intel و لینوکس اجرا می‌شود. نسخه‌ی قدیمی‌تر دارید؟ همان دستور را بزنید؛ ورودهای ذخیره‌شده دست نمی‌خورند.

## پنجره

<p align="center">
  <img src="./assets/readme/pages.webp" width="100%" alt="سه صفحه از پنجره: گفتگوهای همه‌ی حساب‌ها، یک گفتگو با حساب‌هایی که می‌تواند به آن‌ها برود، و مصرف به تفکیک روز، مدل و پروژه">
</p>

- **برای تعویض، روی حساب بزنید.** برنامه‌ی Claude بسته می‌شود، ورودش عوض می‌شود و دوباره باز می‌شود. چند ثانیه‌ی اول هنوز می‌توانید منصرف شوید.
- **آخرین گفتگو همراهتان می‌آید** تا از همان‌جا ادامه دهید. اگر نخواهید، با یک کلید خاموش می‌شود.
- **همه‌ی گفتگوها، یک جست‌وجو.** نقطه‌های رنگی نشان می‌دهند هر گفتگو در کدام حساب‌هاست. آن را کپی کنید، منتقل کنید یا به‌صورت صفحه‌ی وب ذخیره کنید.
- **مرتب کردن با یک دکمه.** فهرست گفتگوی همه‌ی حساب‌ها را یکی کنید، یا گفتگوهایی را که از سایدبار افتاده‌اند برگردانید.
- **دکمه‌ی Undo** در پیام بعد از هر تغییر گفتگو هست و بعد از آن هم در بخش Activity می‌ماند.

پنجره با ظاهر Liquid Glass باز می‌شود. تم دیگر، کارت‌های رنگی است و هر دو حالت روشن و تیره دارند.

<p align="center">
  <img src="./assets/readme/themes.webp" width="100%" alt="دو تم پنجره، Liquid Glass و کارت‌های رنگی، هر کدام تیره و روشن">
</p>

### کوچک و سریع

<p align="center">
  <a href="https://github.com/anomalyco/blood"><img src="./assets/readme/blood.svg" width="230" alt="Blood"></a>
</p>

این پنجره با [Blood](https://github.com/anomalyco/blood) نوشته شده است؛ زبان تازه‌ای که یک برنامه‌ی بومی کوچک می‌سازد و مستقیم روی کارت گرافیک رسم می‌کند. مرورگری داخلش نیست.

| ۲ مگابایت | کمتر از ۱ میلی‌ثانیه | ۰٫۱٪ | صفر |
| :-: | :-: | :-: | :-: |
| حجم کل پنجره | برای ساختن هر فریم؛ نمایشگر ۶۰ هرتز برای هر فریم ۱۶٫۷ میلی‌ثانیه وقت می‌دهد | مصرف پردازنده وقتی باز است و کاری نمی‌کند | بار خواندن فایل وقتی پنجره‌ی دیگری جلوی آن است |

<sub>مصرف پردازنده و خواندن فایل روی یک لپ‌تاپ با ویندوز ۱۱ اندازه گرفته شده است. صفحه‌ی Settings نشان می‌دهد کامپیوتر خودتان هر فریم را در چه زمانی می‌سازد.</sub>

خود پنجره به داده‌های Claude دست نمی‌زند؛ این کار را برنامه‌ی پشت آن انجام می‌دهد، همان که در ترمینال هم استفاده می‌کنید. پنجره تازه است؛ اگر جایی درست کار نکرد [به ما بگویید](https://github.com/nyxon-tech/claude-switcher/issues). برنامه‌ی ترمینال همان کارها را انجام می‌دهد.

## داخل خود Claude

برای خود Claude Desktop هم یک دکمه هست که به‌صورت افزونه‌ی Claude Code نصب می‌شود. بالای کادر نوشتن یک خط اضافه می‌کند: مانده‌ی سقف مصرف و فهرست حساب‌ها. یک بار این خط را در Claude Code بزنید:

</div>

```text
/plugin install switch-account --marketplace nyxon-tech/claude-switcher
```

<div dir="rtl">

حساب را از همان‌جا انتخاب کنید یا بنویسید <code dir="ltr">/switch work</code>؛ گفتگویی که در آن هستید همراهتان می‌آید. پنجره هم مانده‌ی هر حساب را از همین افزونه می‌گیرد.

## در ترمینال

<p align="center">
  <img src="./assets/readme/terminal.webp" width="100%" alt="برنامه‌ی ترمینال: گفتگوهای همه‌ی حساب‌ها در یک فهرست قابل جست‌وجو، با پیش‌نمایش گفتگوی انتخاب‌شده">
</p>

دستور <code dir="ltr">claude-switcher</code> یک برنامه‌ی تمام‌صفحه باز می‌کند که همه‌ی کارهای پنجره را انجام می‌دهد و چند چیز بیشتر دارد: پیش‌نمایش هر گفتگو، بررسی نصب، و جزئیات هر تغییر. با کیبورد و ماوس کار می‌کند. هر کار یک دستور هم دارد، با خروجی <code dir="ltr">--json</code> و کدهای خروج ثابت.

عنوان‌های فارسی، عربی و عبری درست خوانده می‌شوند، با حروف به‌هم‌چسبیده و از راست به چپ؛ حتی در ترمینال‌هایی مثل Windows Terminal که خودشان این کار را بلد نیستند.

</div>

<details>
<summary><b>All commands</b></summary>

```text
claude-switcher                                 open the app
claude-switcher window                          open the window
claude-switcher list                            saved accounts and chat lists
claude-switcher switch <profile>                switch Claude Desktop to a saved account
claude-switcher save <name>                     save the account Desktop is signed into
claude-switcher add <name>                      get Desktop ready to sign into another account
claude-switcher rename <old> <new>              rename a saved account
claude-switcher remove <name>                   forget a saved account; its chats stay

claude-switcher chats [list] [--lost]           chats, newest first, or the ones to recover
claude-switcher copy --from A --to B <ids...>   copy chats to another account
claude-switcher move --from A --to B <ids...>   move chats to another account
claude-switcher sync --to <list>                make every chat list match this one
claude-switcher rescue [--to <list>] [--all]    recover chats no sidebar shows
claude-switcher export <id> [--format md]       save a chat as a web page or Markdown
claude-switcher undo                            undo the last change
claude-switcher history                         every change made

claude-switcher usage                           tokens by model and project
claude-switcher doctor                          check the setup
claude-switcher config [get|set|list]           settings
claude-switcher update                          update to the latest release
claude-switcher version                         version and build details
```

</details>

<div dir="rtl">

<details dir="rtl">
<summary><b>گزینه‌ها و کدهای خروج</b></summary>

<br>

دستور <code dir="ltr">switch</code> این گزینه‌ها را هم دارد: <code dir="ltr">--bring &lt;session&gt;</code> گفتگو را همراه می‌برد، <code dir="ltr">--background</code> برای تعویض از داخل خود Claude Desktop است، و <code dir="ltr">--force-quit</code> برای وقتی است که Desktop بسته نمی‌شود.

گزینه‌های همه‌ی دستورها: <code dir="ltr">--json</code> (خروجی برای برنامه‌ها)، <code dir="ltr">--yes</code> (بدون پرسیدن)، <code dir="ltr">--no-launch</code> (باز نکردن Desktop)، <code dir="ltr">--theme</code> (رنگ‌ها) و <code dir="ltr">--rtl auto|app|terminal|off</code> (روش رسم عنوان‌های راست‌به‌چپ).

کدهای خروج: <code dir="ltr">0</code> انجام شد، <code dir="ltr">1</code> خطا، <code dir="ltr">2</code> استفاده‌ی نادرست، <code dir="ltr">3</code> رد شده به دلیل ایمنی، <code dir="ltr">4</code> پیدا نشد، <code dir="ltr">5</code> لغو شد.

</details>

## طرز کار

برنامه‌ی Claude Desktop سه چیز روی دیسک نگه می‌دارد و Claude Switcher با هر کدام جداگانه رفتار می‌کند.

<p align="center">
  <img src="./assets/readme/how-it-works.svg" width="100%" alt="‏Claude Desktop فایل‌های ورود، یک فهرست گفتگو برای هر حساب و یک تاریخچه‌ی مشترک نگه می‌دارد. تعویض حساب فایل‌های ورود را جابه‌جا می‌کند، انتقال گفتگو فهرست حساب‌ها را ویرایش می‌کند و بازیابی از روی تاریخچه ورودی می‌سازد. تاریخچه هرگز تغییر نمی‌کند">
</p>

- **تعویض حساب** فایل‌های ورود Desktop (<code dir="ltr">config.json</code>، کوکی‌ها، local storage، چند مگابایت) را بین پوشه‌ی داده‌ی آن و <code dir="ltr">~/.claude-instances/&lt;profile&gt;</code> کپی می‌کند. این فایل‌ها هنگام خروج Desktop دوباره نوشته می‌شوند؛ برای همین اول از آن خواسته می‌شود بسته شود و بعد دوباره باز می‌شود. یا همه‌ی فایل‌ها عوض می‌شوند یا هیچ‌کدام.
- **گفتگوها** دو جا هستند. تاریخچه برای هر مکالمه یک فایل است که بین همه‌ی حساب‌ها مشترک است و فقط خوانده می‌شود. سایدبار برای هر گفتگو یک رکورد کوچک است که هر حساب جداگانه دارد. کپی کردن گفتگو یعنی کپی همین رکورد. همیشه نسخه‌ی جدیدتر می‌ماند.
- **یکی کردن فهرست‌ها** یک حساب را الگو می‌گیرد: گفتگویی که آن‌جا حذف یا بایگانی کرده‌اید، در بقیه هم حذف یا بایگانی می‌شود. گفتگویی که بعد از آن در حساب دیگری ادامه داده‌اید دست نمی‌خورد.
- **ایمنی.** پیش از نوشتن روی یک ورود، بررسی می‌شود که Desktop هنوز به همان حساب وارد باشد؛ اگر نباشد، کار انجام نمی‌شود. هر تغییر گفتگو اول با نسخه‌ی پشتیبان ثبت می‌شود. هر چیز ناشناخته در رکوردها بایت‌به‌بایت حفظ می‌شود.
- **شبکه.** روزی یک بار از GitHub می‌پرسد نسخه‌ی تازه‌ای آمده یا نه، که می‌توانید خاموشش کنید. هنگام آپدیت و اولین باز شدن پنجره هم از GitHub دانلود می‌کند. هیچ چیزی از شما یا گفتگوهایتان جایی فرستاده نمی‌شود.

</div>

<div dir="ltr">

| | Windows | macOS | Linux |
| --- | --- | --- | --- |
| Desktop data | <code dir="ltr">%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc</code> (older builds: <code dir="ltr">%LOCALAPPDATA%\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\Claude</code>; standalone installer: <code dir="ltr">%APPDATA%\Claude</code>) | <code dir="ltr">~/Library/Application Support/Claude</code> | <code dir="ltr">~/.config/Claude</code> |
| Chat history | <code dir="ltr">%USERPROFILE%\.claude\projects</code> | <code dir="ltr">~/.claude/projects</code> | <code dir="ltr">~/.claude/projects</code> |
| Saved logins | <code dir="ltr">%USERPROFILE%\.claude-instances</code> | <code dir="ltr">~/.claude-instances</code> | <code dir="ltr">~/.claude-instances</code> |

</div>

<div dir="rtl">

## پرسش‌ها

<details dir="rtl">
<summary><b>آیا من را از حسابی خارج می‌کند؟</b></summary>

<br>

نه. هرگز Log out را نمی‌زند و به‌جای شما وارد حسابی نمی‌شود. خروج ممکن است یک ورود ذخیره‌شده را از کار بیندازد؛ برای همین افزودن حساب، Desktop را بدون ورود باز می‌کند.

</details>

<details dir="rtl">
<summary><b>ورودهای من کجا هستند و امن است؟</b></summary>

<br>

در <code dir="ltr">~/.claude-instances</code>، به‌صورت کپی همان فایل‌هایی که Desktop در پوشه‌ی خودش دارد، و فقط کاربر شما می‌تواند آن‌ها را بخواند. کوکی‌های داخلشان با کلیدی رمز شده‌اند که در حساب کاربری شما روی همین کامپیوتر می‌ماند؛ پس کپی آن‌ها جای دیگری به کار نمی‌آید. این پوشه را به کسی ندهید و همگام‌سازی نکنید.

</details>

<details dir="rtl">
<summary><b>وقتی سقف مصرف پر شود، خودش حساب را عوض می‌کند؟</b></summary>

<br>

نه، و قرار هم نیست بکند. نشان می‌دهد چقدر مانده و کی دوباره پر می‌شود؛ تعویض همیشه با کلیک خودتان است. این ابزار برای حساب‌هایی است که مال خودتان است، مثلاً یکی برای کار و یکی شخصی، و محدودیت هیچ‌کدام را تغییر نمی‌دهد.

</details>

<details dir="rtl">
<summary><b>من فقط Claude Code را در ترمینال استفاده می‌کنم. به کارم می‌آید؟</b></summary>

<br>

گفتگوهایی که در ترمینال داشته‌اید در بخش گم‌شده‌ها دیده می‌شوند و می‌توانید آن‌ها را به سایدبار هر حسابی ببرید.

</details>

<details dir="rtl">
<summary><b>عنوان فارسی در ترمینال آینه‌ای دیده می‌شود.</b></summary>

<br>

گزینه‌ی *Right-to-left text* را در Settings عوض کنید. بیشتر ترمینال‌ها حروف فارسی و عربی را به هم نمی‌چسبانند و از راست به چپ نمی‌چینند؛ برای همین Claude Switcher این کار را خودش انجام می‌دهد و در ترمینال‌هایی که بلدند (macOS Terminal، iTerm2 نسخه‌ی 3.7 به بالا و Konsole) به متن دست نمی‌زند. اگر ترمینال شما را اشتباه تشخیص داد، همین گزینه درستش می‌کند.

</details>

## ساخت از سورس

</div>

```sh
git clone https://github.com/nyxon-tech/claude-switcher
cd claude-switcher
go test ./...
go run ./cmd/claude-switcher
```

<div dir="rtl">

دستور <code dir="ltr">go run ./tools/demodata -out demo</code> یک محیط ساختگی با سه حساب و چند ده گفتگو می‌سازد و گزینه‌هایی را چاپ می‌کند که Claude Switcher را به آن وصل می‌کنند؛ این‌طور می‌توانید همه‌چیز را دور از پوشه‌های واقعی Claude امتحان کنید. برای پنجره [Blood](https://github.com/anomalyco/blood) هم لازم است؛ <code dir="ltr">./scripts/window-pictures.sh</code> آن را می‌سازد و از همه‌ی صفحه‌ها عکس می‌گیرد. ساختار کد در [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) توضیح داده شده است.

اگر Claude Switcher شما را از خروج و ورودهای تکراری راحت کرد، با یک ستاره کمک کنید بقیه هم پیدایش کنند.

## سپاس

این پروژه در ابتدا فورکی از **[claude-profile-switcher](https://github.com/NeezerGu/claude-profile-switcher)** ساخته‌ی **[@NeezerGu](https://github.com/NeezerGu)** بود؛ پروژه‌ای که فهمید کدام فایل‌های Desktop یک ورود را می‌سازند و چطور می‌شود آن‌ها را بدون آسیب به ماشین مجازی Cowork جابه‌جا کرد. از او برای ساختن و انتشار آن با مجوز MIT ممنونیم؛ این پروژه بدون آن وجود نداشت.

دو فورک از همین پروژه هم به آن برگشته‌اند. یکی کردن فهرست‌ها از کار **[@Xxx00xxX33](https://github.com/Xxx00xxX33/claude-switcher)** آمده است و تغییر ورودی که یا کامل انجام می‌شود یا اصلاً، از کار **[@JittoJoseph](https://github.com/JittoJoseph/claude-switcher)**.

برنامه‌ی ترمینال با [Bubble Tea، Lip Gloss و Fang](https://github.com/charmbracelet) از Charm ساخته شده است و پنجره با [Blood](https://github.com/anomalyco/blood) و Nyxon، فونت خودمان. فایل‌های [window/fonts](./window/fonts/LICENSE.txt) مجوز خودشان را دارند و بقیه‌ی پروژه زیر [مجوز MIT](./LICENSE) است.

این پروژه غیررسمی است، به Anthropic وابسته نیست و تأیید آن را ندارد. نام Claude علامت تجاری Anthropic است.

</div>

<p align="center">
  <a href="https://github.com/nyxon-tech"><img src="./assets/readme/made-by-nyxon.svg" width="220" alt="Made by Nyxon"></a>
  &nbsp;
  <a href="https://github.com/Emadhabibnia1385"><img src="./assets/readme/powered-by-emad.svg" width="220" alt="Powered by Emad Habibnia"></a>
  &nbsp;
  <a href="https://github.com/Parsa5436"><img src="./assets/readme/powered-by-parsa.svg" width="290" alt="Powered by Parsa Amirabadi Zadeh"></a>
</p>
