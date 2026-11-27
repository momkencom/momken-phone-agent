# Google Play listing draft — Momken Phone Agent

## Listing identity
- App name: Momken Phone Agent
- Suggested category: Tools (confirm against the final Play Console category list)
- Default language: English (United States); add Arabic localization.
- Website: https://phone.momken.com/
- Privacy policy: https://phone.momken.com/privacy
- Support page: https://phone.momken.com/support
- Terms: https://phone.momken.com/terms
- Package: com.momken.phoneagent
- Minimum Android: 8.0 / API 26 (verify final release variant)

## Short description (English)
Connect AI agents to your Android phone for real-device testing.

## Short description (Arabic)
اربط وكلاء الذكاء الاصطناعي بهاتف Android للتحكم والاختبار.

## Full description (English)
Momken Phone Agent connects a compatible AI agent to your physical Android phone through the Model Context Protocol (MCP).

Use your phone as a real-device workspace for app inspection and testing:
- Discover installed apps and inspect supported app and device information.
- Read visible interface content and inspect UI elements when Accessibility access is enabled.
- Interact with supported screens using taps, text entry, scrolling and navigation when full-control permissions are enabled.
- Capture and share the screen only after you approve Android's screen-capture prompt.
- Check device, app, network and agent diagnostics.
- Test real user journeys on physical Android hardware.

Connect through a compatible MCP client and authorize only the scopes and device permissions you need. The connected AI service may receive screen text, interface metadata, screenshots and tool results that you ask it to inspect. Avoid displaying passwords, payment details or other sensitive information during a connected session.

Momken Phone Agent is a device bridge, not a code compiler. App builds require a separate development environment and connected build tools.

Requires an Android device running a supported version and a compatible MCP client/service connection. Features vary by device, Android version, permissions and client support.

## Full description (Arabic)
يربط Momken Phone Agent وكيل ذكاء اصطناعي متوافقاً بهاتف Android حقيقي عبر بروتوكول MCP.

استخدم هاتفك كبيئة فعلية لفحص التطبيقات واختبارها:
- استكشاف التطبيقات المثبتة وقراءة معلومات التطبيق والجهاز المتاحة.
- قراءة محتوى الواجهة الظاهر وفحص عناصر الشاشة بعد تفعيل صلاحية إمكانية الوصول.
- التفاعل مع الشاشات المدعومة بالنقر وإدخال النص والتمرير والتنقل عند تفعيل وضع التحكم الكامل.
- مشاركة الشاشة فقط بعد موافقتك على نافذة Android الخاصة بالتقاط الشاشة.
- فحص تشخيصات الجهاز والتطبيق والاتصال والوكيل.
- اختبار تدفقات الاستخدام على جهاز Android فعلي.

اربط التطبيق بعميل MCP متوافق وامنح أقل نطاق من الصلاحيات تحتاج إليه. قد يستقبل عميل الذكاء الاصطناعي المتصل نصوص الشاشة وبيانات عناصر الواجهة ولقطات الشاشة ونتائج الأدوات التي تطلب فحصها. تجنب عرض كلمات المرور أو بيانات الدفع أو المعلومات الحساسة أثناء الجلسة.

Momken Phone Agent جسر للتحكم والفحص، وليس أداة ترجمة أو بناء للشيفرة. يتطلب بناء التطبيقات بيئة تطوير وأدوات بناء منفصلة.

يتطلب جهاز Android مدعوماً واتصالاً بخدمة وعميل MCP متوافقين. تختلف الإمكانات بحسب الجهاز وإصدار Android والصلاحيات والعميل المستخدم.

## Accessibility API disclosure — Play Console declaration draft
Momken Phone Agent is not an accessibility service designed for people with disabilities. It uses Android AccessibilityService as a core device-testing and interaction feature. After a separate in-app disclosure and affirmative consent, the user may enable Accessibility access. When the user explicitly invokes an MCP tool, the service reads the active window's visible text, content descriptions, UI element identifiers, bounds and interaction state. The information is returned to the user's authorized MCP client/AI agent to inspect the requested screen or verify an action. The API also performs narrowly scoped user-requested UI actions such as click, focus, text entry and scrolling when full-control mode is enabled. The service does not read the UI tree in its accessibility event callback; the UI tree is read on explicit tool request.

## Critical policy review — do not submit until resolved
Google Play policy says Accessibility API use must be narrow and clearly understood; it prohibits using the API for an app that autonomously initiates, plans and executes actions or decisions. The current product concept includes AI-orchestrated multi-step workflows (including a batched workflow tool). Obtain a policy review and confirm that the shipped interaction model is permitted before submitting. Do not claim that the disclosure alone guarantees approval. If Google considers the workflow prohibited, redesign the product's Accessibility usage and tool execution model before release.

## Required in-app disclosure
The Android app now shows a separate bilingual disclosure before opening Accessibility Settings for first-time consent, and blocks Accessibility UI reads/actions until affirmative consent is recorded. Verify the disclosure on a real device, including upgrade paths where Accessibility was already enabled before this release.

## Graphics
- App icon: `public/brand/google-play/app-icon-512.png` — 512×512, PNG, alpha, under 1 MiB.
- Feature graphic: `public/brand/google-play/feature-graphic-1024x500.png` — 1024×500 PNG.
- Phone screenshots: NOT YET CAPTURED. Capture 2–8 genuine screenshots from the final release build; do not upload marketing mockups as product screenshots.

## Data safety questionnaire — initial engineering inventory, not a final declaration
Potential data types to assess against the exact release build and all SDKs:
- Personal info: verified email/account identifier from the configured identity provider during sign-in/authorization.
- App activity / app info: installed app labels/package identifiers and active app UI content when corresponding tools are invoked.
- Device or other IDs: app-generated device ID, manufacturer/model label, OAuth/device credentials (raw device credential stored locally encrypted; server stores a hash).
- App info and performance / diagnostics: app-generated crash report and bounded service diagnostic events, plus device/app/network state returned on request.
- Photos and videos / files: screen capture images may be generated and transmitted only after Android screen-capture consent; verify Play's data-type mapping for transient screen content.

Data is transmitted to the Momken service and to the MCP/AI provider selected by the user. The third-party provider's own retention and use are governed by its policy. Complete the Play Data safety form only after reviewing every release dependency, server logging, identity provider, and the final production configuration.

## Still required from the publisher
- Verified public support email and monitored support workflow.
- Legal publisher/contracting entity and country/address details requested by Play Console.
- Defined and implemented data deletion and retention schedule.
- Final Play Console account and app registration.
- Production release build, signing key, target API verification, policy declarations, content rating, target audience and Data safety form.
- Genuine app screenshots and final review on a supported physical Android device.

## Genuine phone screenshot storyboard (capture after the next approved APK build)
1. **Connect your phone** — the app's real home screen showing paired/unpaired state and the primary connection action.
2. **Permission controls** — the real permissions screen showing read-only/full-control modes and Accessibility disclosure entry point.
3. **MCP connection** — a real connected-state screen with device status; redact device IDs and account details.
4. **Real app inspection** — show an actual test app open on the paired phone; use a non-sensitive demo app/account.
5. **Screen sharing consent** — show the Android consent/active session UI only if the final build and Android version visibly support it; do not fabricate system dialogs.
6. **Diagnostics** — show actual bounded agent/device diagnostics with all unique IDs and sensitive data redacted.

Use portrait 9:16 where possible. Keep screenshots unaltered except for permitted redaction and optional external caption layout; never add simulated UI or imply unsupported capabilities.


**Support contact:** phone@momken.com


## Google Play distribution build (0.5.9 / versionCode 43)

The Play-specific Android flavor excludes the Android AccessibilityService from its merged manifest and hides the Accessibility permission tile. This distribution therefore does not provide Accessibility-based UI reading or remote UI interaction. The separate full-control build is not the Google Play distribution. Target SDK is Android 16 / API 36.
