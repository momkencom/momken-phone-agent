<div align="center">

# Momken Phone Agent

**اربط وكلاء الذكاء الاصطناعي بأجهزة Android حقيقية عبر بروتوكول MCP.**

[الموقع](https://phone.momken.com/) · [English README](README.md) · [GitHub](https://github.com/momkencom/momken-phone-agent)

[![License: PolyForm Noncommercial 1.0.0](https://img.shields.io/badge/License-PolyForm_Noncommercial_1.0.0-blue.svg)](LICENSE)

</div>

Momken Phone Agent منصة لتطوير واختبار تطبيقات Android، تتكون من تطبيق مرافق أصلي لنظام Android، وخادم MCP وOAuth بلغة Go، ولوحة ويب مبنية باستخدام Next.js. تتيح المنصة لعميل ذكاء اصطناعي مصرح له فحص جهاز Android فعلي مقترن والتفاعل معه من خلال مجموعة محددة من أدوات التطوير والاختبار.

## مكونات المشروع

- **تطبيق Android المرافق:** مبني باستخدام Kotlin وJetpack Compose، ويوفر ربط الجهاز وخدمة وكيل تعمل في المقدمة وأوضاع تحكم يحددها مالك الجهاز.
- **خادم Go MCP:** يوفر أدوات JSON-RPC ومصادقة OAuth 2.1 وربط الأجهزة وتوجيه الأوامر ونقل إطارات الشاشة.
- **لوحة الويب:** واجهة Next.js لمتابعة حالة الجهاز وعرض الشاشة وإدارة تكاملات MCP والنشاط وتشغيل الأدوات.
- **أتمتة واجهات Android:** فحص الواجهة عبر Accessibility وتنفيذ إجراءات دلالية وإيماءات وفتح التطبيقات والتنقل في Chrome والتقاط لقطات الشاشة وتشغيل مسارات عمل محدودة.
- **أدوات النشر والبناء:** مثبت موجّه لأنظمة Ubuntu/Debian وخدمات Docker Compose وأمثلة إعداد Nginx وسكربتات بناء Android.

## آلية العمل

1. يثبت مالك الجهاز التطبيق المرافق ويربط الجهاز من خلال الموقع.
2. يتصل عميل الذكاء الاصطناعي بنقطة MCP ويكمل تفويض OAuth.
3. يختار المالك وضع التشغيل الدائم: `read_only` أو `full_control`.
4. يستدعي الوكيل أدوات MCP المدعومة، بينما يفرض الخادم وتطبيق Android الصلاحيات ووضع التحكم المحدد.

لا يشارك تطبيق Android كلمة مرور الحساب مع عميل الذكاء الاصطناعي. كما أن بيانات اعتماد الأجهزة فريدة لكل جهاز ومحمية باستخدام Android Keystore.

## الإمكانات

يحتوي كتالوج MCP الحالي لأدوات التطوير والاختبار على 22 أداة:

`android_dev_workflow`، `get_device_info`، `list_apps`، `get_app_info`، `open_app`، `open_chrome`، `install_app`، `read_page`، `get_screen_state`، `wait_for_element`، `click_element`، `focus_element`، `set_element_text`، `scroll`، `tap`، `type_text`، `swipe`، `long_press`، `press_back`، `press_home`، `take_screenshot`، و`wait_for_screen_change`.

تغطي الأدوات معلومات الجهاز والتطبيقات، وفتح التطبيقات، وتثبيت ملفات APK المدعومة، والتنقل في المتصفح، وفحص واجهات Accessibility والتفاعل معها، والإيماءات ولقطات الشاشة وانتظار تغير الشاشة، وتنفيذ مسارات عمل تضم حتى 10 إجراءات محددة.

## الصلاحيات والسلامة

- يتيح وضع `read_only` قراءة معلومات الجهاز والتطبيقات وفحص الشاشة والواجهة ضمن الأدوات المدعومة.
- يضيف وضع `full_control` إمكانية تنفيذ إجراءات التطبيقات والواجهة المدعومة.
- يفرض الخادم وتطبيق Android وضع التحكم المختار؛ ولا يمكن لنطاقات OAuth تجاوزه.
- تظل موافقات Android النظامية إلزامية، بما في ذلك Accessibility والتقاط الشاشة عبر MediaProjection. كما يتطلب تثبيت التطبيقات تأكيد المالك من أداة تثبيت Android.
- يظهر مؤشر مرئي على الجهاز أثناء تنفيذ أوامر وكيل الذكاء الاصطناعي.
- لا تتيح واجهة التطوير الوصول إلى البيانات الشخصية أو محتوى الإشعارات أو مكتبة الوسائط أو تصفح الملفات بشكل عام أو حذف التطبيقات أو تصدير ملفات APK.
- استخدم البرنامج فقط على الأجهزة التي تملكها أو لديك تصريح بإدارتها، وبموافقة واضحة من أصحابها.

## الخدمة المستضافة

يمكن الوصول إلى الخدمة عبر:

- الموقع ولوحة التحكم: [https://phone.momken.com/](https://phone.momken.com/)
- نقطة MCP: [https://phone.momken.com/mcp](https://phone.momken.com/mcp)
- فحص الحالة: [https://phone.momken.com/healthz](https://phone.momken.com/healthz)

تستخدم نقطة MCP بروتوكول OAuth 2.1. تتوفر بيانات اكتشاف OAuth في المسارين `/.well-known/oauth-protected-resource` و`/.well-known/oauth-authorization-server`.

## الاستضافة الذاتية

يتضمن المستودع مثبتًا موجّهًا لأنظمة Ubuntu/Debian. راجع السكربت والإعدادات قبل تشغيلها على الخادم.

```bash
git clone https://github.com/momkencom/momken-phone-agent.git
cd momken-phone-agent
sudo ./install.sh
```

يرشدك المثبت إلى إعداد عنوان HTTPS العام ومُصدر Momken Identity وبيانات اعتماد OAuth المسجلة وإعدادات TURN الاختيارية. كما يجهز الخدمات والإعدادات المطلوبة مع الحفاظ على قاعدة PostgreSQL الحالية عند التحديثات. سجّل عنوان العودة التالي في Momken Identity، وعدّل اسم المضيف إذا لزم:

```text
https://phone.momken.com/identity/callback
```

خيارات مفيدة للمثبت:

```bash
sudo ./install.sh --check
sudo ./install.sh --force
sudo ./install.sh --skip-nginx
sudo ./install.sh --with-android
```

لا ترفع ملفات `.env` أو مجلد `.secrets/` أو أسرار OAuth أو رموز الأجهزة أو مفاتيح التوقيع أو ملفات keystore إلى Git.

## البناء والتطوير

### الخادم الخلفي

```bash
cd server
go test ./...
go build -o momken-phone-agent ./cmd/phone-agent
```

### لوحة الويب

```bash
cd console
npm install
npm run dev
npm test
npm run typecheck
npm run lint
npm run build
```

### تطبيق Android

```bash
./scripts/build-android.sh prod
```

استخدم `./scripts/build-android.sh play` لإنتاج حزمة AAB الخاصة بمتجر Play عند توفر إعدادات التوقيع المطلوبة بشكل آمن. لا ترفع مفاتيح أو بيانات التوقيع إلى المستودع.

في بيئات تطوير Momken، نفّذ عمليات البناء الثقيلة بالتتابع باستخدام `momken-build -- <command>` عند الحاجة. يتضمن المستودع أيضًا `bash scripts/test-installer.sh` لاختبار المثبت.

## هيكل المستودع

| المسار | الوصف |
| --- | --- |
| `app/` | تطبيق Android الأصلي باستخدام Kotlin وCompose |
| `server/` | خادم Go MCP وOAuth وربط الأجهزة والوكيل |
| `console/` | لوحة الويب المبنية باستخدام Next.js |
| `scripts/` | سكربتات التثبيت وبناء Android والاختبار |
| `deploy/` | قوالب النشر وإعدادات الوكيل العكسي |
| `.agents/` | إرشادات الوكلاء وتطوير Android |

## المساهمة

نرحب بفتح Issues وإرسال Pull Requests. يرجى عدم تضمين الأسرار أو البيانات الشخصية أو رموز الأجهزة أو سجلات الإنتاج أو لقطات شاشة تحتوي على معلومات خاصة. أبلغ عن الثغرات الأمنية الحساسة للجهة المسؤولة بشكل خاص بدل نشر تفاصيل الاستغلال.

## الترخيص والاستخدام التجاري

هذا المشروع مرخص بموجب **PolyForm Noncommercial License 1.0.0**. يمكنك استخدام البرنامج ودراسته وتعديله وإعادة توزيعه للأغراض التي يسمح بها الترخيص، مع الاحتفاظ بإشعارات حقوق النشر ونص الترخيص.

**هذا الترخيص لا يمنح إذنًا بالاستخدام التجاري.** للحصول على ترخيص تجاري أو أي صلاحيات تتجاوز شروط PolyForm Noncommercial، يجب الحصول على موافقة كتابية مسبقة من صاحب حقوق النشر.

البرنامج متاح المصدر، لكنه ليس مرخصًا بترخيص مفتوح المصدر معتمد من OSI. راجع ملف [LICENSE](LICENSE) للاطلاع على الشروط الكاملة. وتظل المكتبات والمكونات الخارجية خاضعة لتراخيصها الخاصة.
