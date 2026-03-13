import { Outlet, NavLink } from 'react-router-dom';

function Sidebar() {
  const navItems = [
    { to: '/chats', label: 'Chats' },
    { to: '/api-keys', label: 'API Keys' },
    { to: '/verification', label: 'Verification' },
  ];

  return (
    <aside className="w-48 bg-slate-800 text-white min-h-screen p-4">
      <nav className="space-y-2">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === '/chats'}
            className={({ isActive }) =>
              'block px-4 py-2 rounded ' + (isActive ? 'bg-slate-600' : 'hover:bg-slate-700')
            }
          >
            {item.label}
          </NavLink>
        ))}
        <a
          href="/verify"
          className="block px-4 py-2 rounded hover:bg-slate-700"
        >
          Public Verify
        </a>
      </nav>
    </aside>
  );
}

export default function DashboardLayout() {
  return (
    <div className="flex">
      <Sidebar />
      <main className="flex-1 p-6 bg-slate-100 min-h-screen">
        <Outlet />
      </main>
    </div>
  );
}
