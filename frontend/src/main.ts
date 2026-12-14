import { DatePipe } from '@angular/common';
import { Component, inject } from '@angular/core';
import { bootstrapApplication } from '@angular/platform-browser';
import { HttpClient, HttpErrorResponse, HttpInterceptorFn, provideHttpClient, withInterceptors } from '@angular/common/http';
import { FormsModule } from '@angular/forms';

// The token is kept in memory only, so a page refresh signs the user out.
let token = '';
const auth: HttpInterceptorFn = (req, next) =>
  next(token ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : req);

@Component({
  selector: 'app-root',
  imports: [FormsModule, DatePipe],
  template: `
  <header>
    <h1>Secure Task Management</h1>
    @if (user) { <p>{{ user.name }} <b>{{ user.role }}</b> <button class="quiet" (click)="logout()">Log out</button></p> }
  </header>
  @if (error) { <p class="msg err" role="alert">{{ error }}</p> }
  @if (notice) { <p class="msg ok" role="status">{{ notice }}</p> }

  @if (!user) {
    <form class="panel auth" (ngSubmit)="registering ? register() : login()">
      <nav>
        <button type="button" [class.on]="!registering" (click)="mode(false)">Log in</button>
        <button type="button" [class.on]="registering" (click)="mode(true)">Register</button>
      </nav>
      @if (registering) { <label>Name <input name="name" [(ngModel)]="name"></label> }
      <label>Email <input name="email" type="email" [(ngModel)]="email"></label>
      <label for="password">Password</label>
      <div class="password-field">
        <input id="password" name="password" [type]="showPassword ? 'text' : 'password'" [(ngModel)]="password">
        <button
          type="button"
          class="password-toggle"
          [attr.aria-label]="showPassword ? 'Hide password' : 'Show password'"
          [attr.aria-pressed]="showPassword"
          aria-controls="password"
          (click)="showPassword = !showPassword">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M2.5 12s3.5-6.5 9.5-6.5 9.5 6.5 9.5 6.5-3.5 6.5-9.5 6.5S2.5 12 2.5 12Z"></path>
            <circle cx="12" cy="12" r="3"></circle>
            @if (showPassword) { <path d="m4 4 16 16"></path> }
          </svg>
        </button>
      </div>
      <button>{{ registering ? 'Create account' : 'Log in' }}</button>
    </form>
  } @else {
    <form class="panel new" (ngSubmit)="add()">
      <input name="title" [(ngModel)]="title" placeholder="Task title" aria-label="Title">
      <input name="description" [(ngModel)]="description" placeholder="Description" aria-label="Description">
      <button>Add task</button>
    </form>
    <h2>{{ user.role === 'admin' ? 'All tasks' : 'My tasks' }}</h2>
    @for (t of tasks; track t.id) {
      <article [attr.data-s]="t.status">
        <span class="id">#{{ t.id }}</span>
        @if (edit && edit.id === t.id) {
          <form class="editor" (ngSubmit)="save()">
            <input name="t" [(ngModel)]="edit.title" aria-label="Edit title">
            <textarea name="d" [(ngModel)]="edit.description" aria-label="Edit description"></textarea>
            <select name="s" [(ngModel)]="edit.status" aria-label="Status">
              @for (s of statuses; track s) { <option>{{ s }}</option> }
            </select>
            <button>Save changes</button> <button type="button" class="quiet" (click)="edit = null">Cancel</button>
          </form>
        } @else {
          <div class="body">
            <h3>{{ t.title }}</h3>
            <p>{{ t.description }}</p>
            <small>Created by {{ t.createdBy === user.id ? 'you' : 'user #' + t.createdBy }} on {{ t.createdAt | date: 'd MMM y, h:mm a' }}</small>
          </div>
          <div class="side">
            <span class="status">{{ t.status }}</span>
            <button class="quiet" (click)="open(t.id)">Open</button>
            <button class="quiet danger" (click)="remove(t)">Delete</button>
          </div>
        }
      </article>
    } @empty { <p class="panel">No tasks yet. Add your first task above.</p> }
    @if (page > 0 || tasks.length === 50) {
      <p><button class="quiet" [disabled]="page === 0" (click)="go(page - 1)">Previous</button>
      <button class="quiet" [disabled]="tasks.length < 50" (click)="go(page + 1)">Next</button></p>
    }
  }`,
})
class App {
  http = inject(HttpClient);
  statuses = ['Pending', 'In Progress', 'Completed'];
  user: any = null;
  tasks: any[] = [];
  edit: any = null;
  registering = false;
  showPassword = false;
  page = 0;
  name = ''; email = ''; password = ''; title = ''; description = ''; error = ''; notice = '';

  fail = (e: HttpErrorResponse) => {
    if (e.status === 401 && token) this.logout();
    this.notice = '';
    this.error = e.error?.error ?? 'Cannot reach the server.';
  };
  done(notice: string) { this.notice = notice; this.error = ''; this.edit = null; this.load(); }
  mode(registering: boolean) { this.registering = registering; this.showPassword = false; this.error = this.notice = ''; }
  go(page: number) { this.page = page; this.load(); }
  load() {
    this.http.get<any[]>('/api/tasks', { params: { limit: 50, offset: this.page * 50 } })
      .subscribe({ next: t => this.tasks = t, error: this.fail });
  }
  login() {
    this.http.post<any>('/api/auth/login', { email: this.email, password: this.password })
      .subscribe({ next: r => { token = r.token; this.user = r.user; this.password = ''; this.showPassword = false; this.done(''); }, error: this.fail });
  }
  register() {
    this.http.post('/api/auth/register', { name: this.name, email: this.email, password: this.password })
      .subscribe({ next: () => { this.mode(false); this.password = ''; this.notice = 'Account created. Log in to continue.'; }, error: this.fail });
  }
  logout() { token = ''; this.user = null; this.tasks = []; this.edit = null; this.page = 0; this.notice = ''; }
  add() {
    this.http.post('/api/tasks', { title: this.title, description: this.description })
      .subscribe({ next: () => { this.title = this.description = ''; this.done('Task added.'); }, error: this.fail });
  }
  open(id: number) {
    this.http.get<any>(`/api/tasks/${id}`)
      .subscribe({ next: t => { this.edit = t; this.error = this.notice = ''; }, error: this.fail });
  }
  save() {
    const { id, title, description, status } = this.edit;
    this.http.put(`/api/tasks/${id}`, { title, description, status })
      .subscribe({ next: () => this.done('Changes saved.'), error: this.fail });
  }
  remove(t: any) { this.http.delete(`/api/tasks/${t.id}`).subscribe({ next: () => this.done('Task deleted.'), error: this.fail }); }
}

bootstrapApplication(App, { providers: [provideHttpClient(withInterceptors([auth]))] });
