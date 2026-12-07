// Build echo.c into bin/echo.so and include it in this plugin's ZIP.
export async function home() {
  if (typeof host.capabilities !== "function") {
    return { title: "Android process probe", description: "This host does not provide the Android extension." };
  }
  const caps = host.capabilities();
  if (!caps.process.granted || !caps.process.programs["bin/echo"]) {
    return { title: "Android process probe", description: JSON.stringify(caps) };
  }
  const child = host.spawn("bin/echo", []);
  child.write("hello\n");
  child.closeStdin();
  const line = await child.readLine();
  const eof = await child.readLine();
  const code = await child.wait();
  return { title: "Android process probe", description: JSON.stringify({ line, eof, code }) };
}
