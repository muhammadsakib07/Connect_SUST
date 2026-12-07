export default function AdminDashboard({ currentUser, onBack }) {
  return (
    <main>
      <header>
        <h1>Admin Dashboard</h1>
        <p>Signed in as {currentUser?.full_name || "Administrator"}</p>
        {onBack && (
          <button type="button" onClick={onBack}>
            Back
          </button>
        )}
      </header>
    </main>
  );
}