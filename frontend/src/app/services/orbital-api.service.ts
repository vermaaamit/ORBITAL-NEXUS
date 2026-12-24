import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface LoginResponse {
  access_token: string;
  token_type: string;
  expires_at: string;
  user: { id: string; email: string; full_name: string; roles: string[] };
}

@Injectable({ providedIn: 'root' })
export class OrbitalApiService {
  private token = '';

  constructor(private http: HttpClient) {}

  setToken(token: string): void {
    this.token = token;
  }

  private headers(): HttpHeaders {
    return this.token ? new HttpHeaders({ Authorization: `Bearer ${this.token}` }) : new HttpHeaders();
  }

  login(email: string, password: string): Observable<LoginResponse> {
    return this.http.post<LoginResponse>('/api/v1/auth/login', { email, password });
  }

  getHealth(): Observable<any> {
    return this.http.get('/healthz');
  }

  listInventory(): Observable<any[]> {
    return this.http.get<any[]>('/api/v1/inventory', { headers: this.headers() });
  }

  getTopology(): Observable<any> {
    return this.http.get('/api/v1/topology', { headers: this.headers() });
  }

  listAlarms(): Observable<any[]> {
    return this.http.get<any[]>('/api/v1/alarms', { headers: this.headers() });
  }

  listIncidents(): Observable<any[]> {
    return this.http.get<any[]>('/api/v1/incidents', { headers: this.headers() });
  }

  listApprovals(): Observable<any[]> {
    return this.http.get<any[]>('/api/v1/approvals', { headers: this.headers() });
  }

  queryCopilot(prompt: string): Observable<any> {
    return this.http.post('/api/v1/copilot/query', { prompt }, { headers: this.headers() });
  }
}
