import type { AppLocale } from "./locales";
import { zhCN } from "./messages/zh-CN";
import { zhCN as createZhCN } from "./messages/areas/create/zh-CN";
import { zhCN as libraryZhCN } from "./messages/areas/library/zh-CN";
import { zhCN as accountZhCN } from "./messages/areas/account/zh-CN";
import { zhCN as canvasPageZhCN } from "./messages/areas/canvasPage/zh-CN";
import { zhCN as canvasAZhCN } from "./messages/areas/canvasA/zh-CN";
import { zhCN as canvasBZhCN } from "./messages/areas/canvasB/zh-CN";
import { zhCN as canvasCZhCN } from "./messages/areas/canvasC/zh-CN";
import { zhCN as dramaZhCN } from "./messages/areas/drama/zh-CN";
import { zhCN as ecommerceZhCN } from "./messages/areas/ecommerce/zh-CN";
import { personalAppearanceMessages } from "./personal-appearance-messages";
import { personalAvatarMessages } from "./personal-avatar-messages";
import { membershipMessages } from "./membership-messages";

export type TranslationBundle = Record<string, unknown>;

export function buildZhCNBundle(): TranslationBundle {
    return {
        ...zhCN,
        personalAppearance: personalAppearanceMessages["zh-CN"],
        personalAvatar: personalAvatarMessages["zh-CN"],
        membership: membershipMessages["zh-CN"],
        create: createZhCN,
        library: libraryZhCN,
        account: accountZhCN,
        canvasPage: canvasPageZhCN,
        canvasA: canvasAZhCN,
        canvasB: canvasBZhCN,
        canvasC: canvasCZhCN,
        drama: dramaZhCN,
        ecommerce: ecommerceZhCN,
    };
}

function composeLocaleBundle(
    locale: AppLocale,
    core: object,
    areas: {
        create: object;
        library: object;
        account: object;
        canvasPage: object;
        canvasA: object;
        canvasB: object;
        canvasC: object;
        drama: object;
        ecommerce: object;
    },
): TranslationBundle {
    return {
        ...core,
        personalAppearance: personalAppearanceMessages[locale],
        personalAvatar: personalAvatarMessages[locale],
        membership: membershipMessages[locale],
        ...areas,
    };
}

/**
 * 除默认回退语言 zh-CN 外，其余五种语言按当前设备语言按需加载，
 * 避免首屏打包并下载全部六套翻译目录（约 900KB+）。
 */
export async function loadLocaleBundle(locale: AppLocale): Promise<TranslationBundle> {
    switch (locale) {
        case "zh-CN":
            return buildZhCNBundle();
        case "en-US": {
            const [core, create, library, account, canvasPage, canvasA, canvasB, canvasC, drama, ecommerce] = await Promise.all([
                import("./messages/en-US"),
                import("./messages/areas/create/en-US"),
                import("./messages/areas/library/en-US"),
                import("./messages/areas/account/en-US"),
                import("./messages/areas/canvasPage/en-US"),
                import("./messages/areas/canvasA/en-US"),
                import("./messages/areas/canvasB/en-US"),
                import("./messages/areas/canvasC/en-US"),
                import("./messages/areas/drama/en-US"),
                import("./messages/areas/ecommerce/en-US"),
            ]);
            return composeLocaleBundle(locale, core.enUS, {
                create: create.enUS,
                library: library.enUS,
                account: account.enUS,
                canvasPage: canvasPage.enUS,
                canvasA: canvasA.enUS,
                canvasB: canvasB.enUS,
                canvasC: canvasC.enUS,
                drama: drama.enUS,
                ecommerce: ecommerce.enUS,
            });
        }
        case "fr-FR": {
            const [core, create, library, account, canvasPage, canvasA, canvasB, canvasC, drama, ecommerce] = await Promise.all([
                import("./messages/fr-FR"),
                import("./messages/areas/create/fr-FR"),
                import("./messages/areas/library/fr-FR"),
                import("./messages/areas/account/fr-FR"),
                import("./messages/areas/canvasPage/fr-FR"),
                import("./messages/areas/canvasA/fr-FR"),
                import("./messages/areas/canvasB/fr-FR"),
                import("./messages/areas/canvasC/fr-FR"),
                import("./messages/areas/drama/fr-FR"),
                import("./messages/areas/ecommerce/fr-FR"),
            ]);
            return composeLocaleBundle(locale, core.frFR, {
                create: create.frFR,
                library: library.frFR,
                account: account.frFR,
                canvasPage: canvasPage.frFR,
                canvasA: canvasA.frFR,
                canvasB: canvasB.frFR,
                canvasC: canvasC.frFR,
                drama: drama.frFR,
                ecommerce: ecommerce.frFR,
            });
        }
        case "de-DE": {
            const [core, create, library, account, canvasPage, canvasA, canvasB, canvasC, drama, ecommerce] = await Promise.all([
                import("./messages/de-DE"),
                import("./messages/areas/create/de-DE"),
                import("./messages/areas/library/de-DE"),
                import("./messages/areas/account/de-DE"),
                import("./messages/areas/canvasPage/de-DE"),
                import("./messages/areas/canvasA/de-DE"),
                import("./messages/areas/canvasB/de-DE"),
                import("./messages/areas/canvasC/de-DE"),
                import("./messages/areas/drama/de-DE"),
                import("./messages/areas/ecommerce/de-DE"),
            ]);
            return composeLocaleBundle(locale, core.deDE, {
                create: create.deDE,
                library: library.deDE,
                account: account.deDE,
                canvasPage: canvasPage.deDE,
                canvasA: canvasA.deDE,
                canvasB: canvasB.deDE,
                canvasC: canvasC.deDE,
                drama: drama.deDE,
                ecommerce: ecommerce.deDE,
            });
        }
        case "ja-JP": {
            const [core, create, library, account, canvasPage, canvasA, canvasB, canvasC, drama, ecommerce] = await Promise.all([
                import("./messages/ja-JP"),
                import("./messages/areas/create/ja-JP"),
                import("./messages/areas/library/ja-JP"),
                import("./messages/areas/account/ja-JP"),
                import("./messages/areas/canvasPage/ja-JP"),
                import("./messages/areas/canvasA/ja-JP"),
                import("./messages/areas/canvasB/ja-JP"),
                import("./messages/areas/canvasC/ja-JP"),
                import("./messages/areas/drama/ja-JP"),
                import("./messages/areas/ecommerce/ja-JP"),
            ]);
            return composeLocaleBundle(locale, core.jaJP, {
                create: create.jaJP,
                library: library.jaJP,
                account: account.jaJP,
                canvasPage: canvasPage.jaJP,
                canvasA: canvasA.jaJP,
                canvasB: canvasB.jaJP,
                canvasC: canvasC.jaJP,
                drama: drama.jaJP,
                ecommerce: ecommerce.jaJP,
            });
        }
        case "ko-KR": {
            const [core, create, library, account, canvasPage, canvasA, canvasB, canvasC, drama, ecommerce] = await Promise.all([
                import("./messages/ko-KR"),
                import("./messages/areas/create/ko-KR"),
                import("./messages/areas/library/ko-KR"),
                import("./messages/areas/account/ko-KR"),
                import("./messages/areas/canvasPage/ko-KR"),
                import("./messages/areas/canvasA/ko-KR"),
                import("./messages/areas/canvasB/ko-KR"),
                import("./messages/areas/canvasC/ko-KR"),
                import("./messages/areas/drama/ko-KR"),
                import("./messages/areas/ecommerce/ko-KR"),
            ]);
            return composeLocaleBundle(locale, core.koKR, {
                create: create.koKR,
                library: library.koKR,
                account: account.koKR,
                canvasPage: canvasPage.koKR,
                canvasA: canvasA.koKR,
                canvasB: canvasB.koKR,
                canvasC: canvasC.koKR,
                drama: drama.koKR,
                ecommerce: ecommerce.koKR,
            });
        }
    }
}
