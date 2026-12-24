import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { OrbitalApiService } from './services/orbital-api.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div style="padding: 24px; max-width: 1120px; margin: 0 auto;">
      <header style="display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #253359;padding-bottom:12px;">
        <div>
          <h1 style="margin:0;font-size:20px;">ORBITAL-NEXUS Operator Console (Angular)</h1>
          <small style="color:#a78bfa;">DATA ORIGIN: SIMULATED</small>
        </div>
        <span style="font-size:13px;color:#8fa3c7;">Gateway: {{ health?.status || 'connecting...' }}</span>
      </header>
      <section style="display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-top:18px;">
        <div style="background:#121a30;border:1px solid #253359;border-radius:10px;padding:16px;">
          <div style="color:#8fa3c7;font-size:12px;">Inventory Elements</div>
          <div style="font-size:28px;font-weight:700;">{{ inventory.length }}</div>
        </div>
        <div style="background:#121a30;border:1px solid #253359;border-radius:10px;padding:16px;">
          <div style="color:#8fa3c7;font-size:12px;">Active Alarms</div>
          <div style="font-size:28px;font-weight:700;">{{ alarms.length }}</div>
        </div>
        <div style="background:#121a30;border:1px solid #253359;border-radius:10px;padding:16px;">
          <div style="color:#8fa3c7;font-size:12px;">Approvals</div>
          <div style="font-size:28px;font-weight:700;">{{ approvals.length }}</div>
        </div>
      </section>
      <p style="margin-top:20px;color:#8fa3c7;font-size:13px;">
        Run <code>npm install &amp;&amp; npm start</code> inside <code>frontend/</code> to launch this Angular workspace against the Gateway on port 8080.
        For instant zero-dependency preview, open <code>http://localhost:8080/</code> directly.
      </p>
    </div>
  `,
})
export class AppComponent implements OnInit {
  health: any = null;
  inventory: any[] = [];
  alarms: any[] = [];
  approvals: any[] = [];

  constructor(private api: OrbitalApiService) {}

  ngOnInit(): void {
    this.api.getHealth().subscribe({ next: (h) => (this.health = h), error: () => {} });
    this.api.listInventory().subscribe({ next: (r) => (this.inventory = r), error: () => {} });
    this.api.listAlarms().subscribe({ next: (r) => (this.alarms = r), error: () => {} });
    this.api.listApprovals().subscribe({ next: (r) => (this.approvals = r), error: () => {} });
  }
}
