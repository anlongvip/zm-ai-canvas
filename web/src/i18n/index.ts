import i18next from "i18next";
import { initReactI18next } from "react-i18next";

import { useLocaleStore } from "@/stores/use-locale-store";
import { DEFAULT_LOCALE, type AppLocale } from "./locales";
import { buildZhCNBundle, loadLocaleBundle } from "./locale-bundles";

/**
 * 应用唯一的 i18next 实例。默认同步内联 zh-CN 作为回退语言，
 * 其余语言按设备偏好动态加载，避免首屏携带全部六套翻译目录。
 */
export const i18n = i18next.createInstance();

const loadedLocales = new Set<AppLocale>([DEFAULT_LOCALE]);
const pendingLoads = new Map<AppLocale, Promise<void>>();

void i18n.use(initReactI18next).init({
    resources: {
        [DEFAULT_LOCALE]: { translation: buildZhCNBundle() },
    },
    lng: useLocaleStore.getState().locale,
    fallbackLng: DEFAULT_LOCALE,
    initAsync: false,
    returnNull: false,
    interpolation: { escapeValue: false },
});

/** 指定语言的翻译目录是否已在内存中就绪（zh-CN 始终同步就绪）。 */
export function isLocaleBundleLoaded(locale: AppLocale): boolean {
    return loadedLocales.has(locale);
}

/** 确保指定语言的翻译目录已加载进 i18next；zh-CN 同步就绪，无需网络请求。 */
export function ensureLocaleBundle(locale: AppLocale): Promise<void> {
    if (loadedLocales.has(locale)) return Promise.resolve();
    const inflight = pendingLoads.get(locale);
    if (inflight) return inflight;
    const task = loadLocaleBundle(locale)
        .then((bundle) => {
            i18n.addResourceBundle(locale, "translation", bundle, true, true);
            loadedLocales.add(locale);
            if (useLocaleStore.getState().locale === locale) {
                return i18n.changeLanguage(locale).then(() => undefined);
            }
        })
        .finally(() => {
            pendingLoads.delete(locale);
        });
    pendingLoads.set(locale, task);
    return task;
}

if (useLocaleStore.getState().locale !== DEFAULT_LOCALE) {
    void ensureLocaleBundle(useLocaleStore.getState().locale);
}

useLocaleStore.subscribe((state, previous) => {
    if (state.locale === previous.locale) return;
    void i18n.changeLanguage(state.locale);
    if (!loadedLocales.has(state.locale)) void ensureLocaleBundle(state.locale);
});

/** 当前界面语言；用于 Intl 日期与数字格式化。 */
export function currentLocale(): AppLocale {
    return useLocaleStore.getState().locale;
}

/** 非组件代码（服务层、工具函数）使用的翻译函数。 */
export function translate(key: string, options?: Record<string, unknown>): string {
    return i18n.t(key, options) as string;
}

/**
 * 用户切换界面语言：保存偏好后整页刷新。部分文案在模块加载或缓存数据里生成，
 * 只靠组件重渲染会出现新旧语言混排；刷新保证整页使用同一种语言。
 */
export function switchLocale(next: AppLocale) {
    if (next === currentLocale()) return;
    useLocaleStore.getState().setLocale(next);
    if (typeof window !== "undefined") window.location.reload();
}
