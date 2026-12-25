import { useEffect, useState } from "react";
import type { Account, Resident } from "@umoja/shared";
import { api } from "./api";

export default function App() {
    const [ready, setReady] = useState(false);
    const [authenticated, setAuthenticated] = useState(false);
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [residents, setResidents] = useState<Resident[]>([]);
    const [accounts, setAccounts] = useState<Account[]>([]);
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    useEffect(() => {
        api.hasSession().then(async (hasSession) => {
            setAuthenticated(hasSession);
            setReady(true);
            if (hasSession) {
                await loadData();
            }
        });
    }, []);

    async function loadData() {
        try {
            const [residentList, accountList] = await Promise.all([
                api.listResidents(),
                api.listAccounts(),
            ]);
            setResidents(residentList);
            setAccounts(accountList);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Failed to load data");
        }
    }

    async function handleLogin(event: React.FormEvent) {
        event.preventDefault();
        setBusy(true);
        setError(null);
        try {
            await api.login(email, password);
            setAuthenticated(true);
            await loadData();
        } catch (err) {
            setError(err instanceof Error ? err.message : "Login failed");
        } finally {
            setBusy(false);
        }
    }

    async function handleLogout() {
        await api.logout();
        setAuthenticated(false);
        setResidents([]);
        setAccounts([]);
    }

    if (!ready) {
        return <p style={{ padding: 24 }}>Loading...</p>;
    }

    if (!authenticated) {
        return (
            <main style={{ maxWidth: 380, margin: "80px auto", fontFamily: "sans-serif" }}>
                <h1>Umoja Admin</h1>
                <form onSubmit={handleLogin}>
                    <label style={{ display: "block", marginBottom: 12}}>
                        Email
                        <input
                            type="email"
                            value={email}
                            onChange={(event) => setEmail(event.target.value)}
                            required
                            style={{ display: "block", width: "100%", padding: 8 }}
                        />
                    </label>
                    <label style={{ display: "block", marginBottom: 12 }}>
                        Password
                        <input
                            type="password"
                            value={password}
                            onChange={(event) => setPassword(event.target.value)}
                            required
                            style={{ display: "block", width: "100%", padding: 8 }}
                        />
                    </label>
                    {error && <p style={{ color: "crimson" }}>{error}</p>}
                    <button type="submit" disabled={busy}>
                        {busy ? "Signing in..." : "Sign in"}
                    </button>
                </form>
            </main>
        );
    }

    return (
        <main style={{ padding: 24, fontFamily: "sans-serif" }}>
            <header
                style={{
                    display: "flex",
                    justifyContent: "space-betwen",
                    alignItems: "center",
                }}
            >
                <h1>Umoja Admin</h1>
                <button onClick={handleLogout}>Sign Out</button>
            </header>

            {error && <p style={{ color: "crimson" }}>{error}</p>}

            <section>
                <h2>Residents</h2>
                <table style={{ borderCollapse: "collapse", width: "100%" }}>
                    <thead>
                        <tr>
                            <th align="left">ID</th>
                            <th align="left">Name</th>
                            <th align="left">Address</th>
                            <th align="left">Registered Voter</th>
                        </tr>
                    </thead>
                    <tbody>
                        {residents.map((resident) => (
                            <tr key={resident.id}>
                                <td>{resident.id}</td>
                                <td>{resident.name}</td>
                                <td>{resident.address}</td>
                                <td>{resident.registeredVoter ? "Yes" : "No"}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </section>

            <section style={{ marginTop: 32 }}>
                <h2>Accounts</h2>
                <table style={{ borderCollapse: "collapse", width: "100%" }}>
                    <thead>
                        <tr>
                            <th align="left">Account ID</th>
                            <th align="left">Email</th>
                            <th align="left">Role</th>
                            <th align="left">Resident ID</th>
                        </tr>
                    </thead>
                    <tbody>
                        {accounts.map((account: Account) => (
                            <tr key={account.id}>
                                <td>{account.id}</td>
                                <td>{account.email}</td>
                                <td>{account.role}</td>
                                <td>{account.resident_id ?? "-"}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </section>
        </main>
    );
}