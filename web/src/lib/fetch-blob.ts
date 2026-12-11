/**
 * 读取本地 blob:/data: 或远程媒体响应为 Blob，统一校验 response.ok，
 * 避免 403/404/502 的 HTML/JSON 错误页被静默当成媒体二进制写入或上传。
 */
export async function fetchCheckedBlob(url: string, init?: RequestInit): Promise<Blob> {
    const response = await fetch(url, init);
    if (!response.ok) {
        throw new Error(`媒体资源读取失败（HTTP ${response.status}）`);
    }
    return response.blob();
}
