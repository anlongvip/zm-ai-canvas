import { getFeatureAvailability } from "@/services/api/auth";
import { useUserStore } from "@/stores/use-user-store";

// 独立于 user-session.ts 导出，避免 router.tsx 中的 RequireFeature
// 将整条 user-data-sync 与画布/素材大 store 链静态拉入首屏 app-bootstrap。
export async function refreshFeatureAvailability() {
    const payload = await getFeatureAvailability();
    useUserStore.getState().setFeatures(payload.features);
    return payload.features;
}
