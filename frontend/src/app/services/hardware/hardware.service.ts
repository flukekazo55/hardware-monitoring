import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../../environments/environment';
import { ApiResponse, HardwareInfo, HardwareSnapshot } from '../../shared/stores/hardware/hardware.model';

@Injectable({ providedIn: 'root' })
export class HardwareService {
  private readonly apiBaseUrl = environment.apiUrl;
  private readonly websocketBaseUrl = environment.wsUrl;

  constructor(private readonly http: HttpClient) {}

  getHardwareInfo(): Observable<HardwareInfo> {
    return this.http
      .get<ApiResponse<HardwareInfo>>(`${this.apiBaseUrl}/api/v1/hardware/info`)
      .pipe(map((response) => this.toHardwareInfo(response)));
  }

  streamHardwareSnapshots(): Observable<HardwareSnapshot> {
    return new Observable<HardwareSnapshot>((subscriber) => {
      const ws = new WebSocket(`${this.websocketBaseUrl}/ws/hardware`);
      let closedByTeardown = false;

      ws.onmessage = (event: MessageEvent<string>) => {
        try {
          const payload = this.parseSnapshotPayload(event.data);
          subscriber.next(this.toHardwareSnapshot(payload));
        } catch (error: unknown) {
          subscriber.error(error);
        }
      };

      ws.onerror = () => {
        subscriber.error(new Error('WebSocket connection error'));
      };

      ws.onclose = () => {
        if (closedByTeardown) {
          subscriber.complete();
          return;
        }

        subscriber.error(new Error('WebSocket connection closed'));
      };

      return () => {
        closedByTeardown = true;
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
          ws.close();
        }
      };
    });
  }

  private toHardwareInfo(response: ApiResponse<HardwareInfo>): HardwareInfo {
    if (!response.data) {
      throw new Error(response.error ?? 'Invalid hardware info response');
    }

    return response.data;
  }

  private parseSnapshotPayload(rawPayload: string): ApiResponse<HardwareSnapshot> {
    const parsed: unknown = JSON.parse(rawPayload);
    if (!parsed || typeof parsed !== 'object') {
      throw new Error('Invalid hardware snapshot payload');
    }

    return parsed as ApiResponse<HardwareSnapshot>;
  }

  private toHardwareSnapshot(response: ApiResponse<HardwareSnapshot>): HardwareSnapshot {
    if (!response.data) {
      throw new Error(response.error ?? 'Invalid hardware snapshot response');
    }

    return response.data;
  }
}
