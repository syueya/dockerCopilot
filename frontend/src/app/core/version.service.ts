import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { ApiResponse } from './compose.service';

export interface VersionInfo {
  version: string;
  buildDate: string;
}

/** ISO 8601 构建时间（如 2026-11-30T06:55:29Z，CI 统一写入 UTC） */
const ISO_BUILD_DATE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/;

function pad(n: number): string {
  return n < 10 ? `0${n}` : `${n}`;
}

/**
 * 把后端返回的构建时间转成用户本地时间，固定 yyyy-MM-dd HH:mm:ss 格式。
 * CI 写入的是 UTC，直接展示会少 8 小时；非 ISO 格式（本地脚本 date 输出）原样返回。
 */
export function formatBuildDate(raw: string): string {
  if (!raw || !ISO_BUILD_DATE.test(raw)) return raw;
  const ts = Date.parse(raw);
  if (Number.isNaN(ts)) return raw;
  const d = new Date(ts);
  return (
    `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ` +
    `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
  );
}

export interface HealthInfo {
  status: string;
  version: string;
  docker: string;
}

@Injectable({ providedIn: 'root' })
export class VersionService {
  private readonly http = inject(HttpClient);
  local(): Observable<ApiResponse<VersionInfo>> {
    return this.http.get<ApiResponse<VersionInfo>>('/api/version?type=local');
  }
  /** 检查远端是否有新版本；code=200 时 data.remoteVersion 为远端版本号（与本地相同即无更新） */
  remote(): Observable<ApiResponse<{ remoteVersion: string }>> {
    return this.http.get<ApiResponse<{ remoteVersion: string }>>(
      '/api/version?type=remote',
    );
  }
  /** 下载并落盘更新包；成功后后端约 10 秒自动退出，由容器重启拉起新版本 */
  updateProgram(): Observable<ApiResponse<unknown>> {
    return this.http.put<ApiResponse<unknown>>('/api/program', {});
  }
  /** 不鉴权的存活探测，用于自更新后等待服务恢复；响应头/体含当前版本号 */
  health(): Observable<HealthInfo> {
    return this.http.get<HealthInfo>('/healthz');
  }
}
