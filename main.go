// Command bem-rotor is a horizontal-axis wind turbine blade element
// momentum (BEM) calculator. It iterates the axial and tangential
// induction factors, applies the Prandtl tip loss and the Glauert
// correction, and reports the local angles of attack, the per-station
// thrust/torque and the global Cp against the Betz limit.
//
// Usage:
//
//	bem-rotor -http :8080                          serve the web console
//	bem-rotor -solve example/three-blade.json      print the rotor result
//	bem-rotor -stations example/three-blade.json   print per-station loads as JSON
//	bem-rotor -csv example/three-blade.json        print per-station loads as CSV
//	bem-rotor -trace example/three-blade.json      print the convergence trace
//	bem-rotor -derive example/three-blade.json     print the derived geometry
//	bem-rotor -check example/three-blade.json      run the cross-rule checks
//	bem-rotor -version
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
	"bem-rotor/internal/webapi"
)

//go:embed web
var webFS embed.FS

func main() {
	httpAddr := flag.String("http", "", "serve the web console on this address (e.g. :8080)")
	solveFile := flag.String("solve", "", "solve a case JSON file and print the rotor result")
	stationsFile := flag.String("stations", "", "solve a case JSON file and print the per-station loads as JSON")
	csvFile := flag.String("csv", "", "solve a case JSON file and print the per-station loads as CSV")
	traceFile := flag.String("trace", "", "solve a case JSON file and print the convergence trace")
	deriveFile := flag.String("derive", "", "print the derived geometry of a case JSON file")
	checkFile := flag.String("check", "", "run the cross-rule checks on a case JSON file")
	tol := flag.Float64("tol", 0, "iteration tolerance (0 = default 1e-6)")
	maxIter := flag.Int("maxiter", 0, "iteration cap (0 = default 300)")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *version {
		fmt.Println("bem-rotor 1.0.0")
		return
	}
	if *httpAddr != "" {
		if err := serveHTTP(*httpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *solveFile != "" {
		if err := runSolve(*solveFile, *tol, *maxIter); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *stationsFile != "" {
		if err := runStations(*stationsFile, *tol, *maxIter); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *csvFile != "" {
		if err := runCSV(*csvFile, *tol, *maxIter); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *traceFile != "" {
		if err := runTrace(*traceFile, *tol, *maxIter); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *deriveFile != "" {
		if err := runDerive(*deriveFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *checkFile != "" {
		if err := runCheck(*checkFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	flag.Usage()
	os.Exit(2)
}

// loadCase loads the case file, or the built-in three-blade example when
// the path is empty.
func loadCase(path string) (*spec.RotorSpec, error) {
	if path == "" {
		return spec.ThreeBladeSpec(), nil
	}
	return spec.LoadFile(path)
}

// buildSolver constructs a solver with the given tolerance and iteration
// cap overrides (zero keeps the defaults).
func buildSolver(cs *spec.RotorSpec, tol float64, maxIter int) (*bem.Solver, error) {
	opts := bem.DefaultOptions()
	if tol > 0 {
		opts.Tolerance = tol
	}
	if maxIter > 0 {
		opts.MaxIter = maxIter
	}
	return bem.NewSolver(cs, opts)
}

// runSolve solves the case and prints the human-readable rotor result.
// A non-converged solve prints the partial numbers followed by the
// failure message and exits non-zero.
func runSolve(path string, tol float64, maxIter int) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	sol, err := buildSolver(cs, tol, maxIter)
	if err != nil {
		return err
	}
	res, err := sol.Solve()
	fmt.Fprint(os.Stdout, res.String())
	if err != nil {
		fmt.Fprintln(os.Stdout, "failure:", err)
	}
	return err
}

// runStations solves the case and prints the per-station loads as JSON.
func runStations(path string, tol float64, maxIter int) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	sol, err := buildSolver(cs, tol, maxIter)
	if err != nil {
		return err
	}
	res, err := sol.Solve()
	data, jerr := json.MarshalIndent(res, "", "  ")
	if jerr != nil {
		return jerr
	}
	fmt.Fprintln(os.Stdout, string(data))
	return err
}

// runCSV solves the case and prints the per-station loads as CSV.
func runCSV(path string, tol float64, maxIter int) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	sol, err := buildSolver(cs, tol, maxIter)
	if err != nil {
		return err
	}
	res, err := sol.Solve()
	if err != nil {
		return err
	}
	return res.WriteCSV(os.Stdout)
}

// runTrace solves the case and prints the convergence trace.
func runTrace(path string, tol float64, maxIter int) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	sol, err := buildSolver(cs, tol, maxIter)
	if err != nil {
		return err
	}
	res, trace, err := sol.SolveWithTrace()
	fmt.Fprint(os.Stdout, res.String())
	if len(trace) > 0 {
		fmt.Fprintln(os.Stdout, "\nconvergence trace (iteration, max residual):")
		if terr := bem.WriteTrace(trace, os.Stdout); terr != nil {
			return terr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stdout, "failure:", err)
	}
	return err
}

// runDerive prints the derived geometry of a case document.
func runDerive(path string) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	g, err := cs.Derive()
	if err != nil {
		return err
	}
	data, jerr := json.MarshalIndent(g, "", "  ")
	if jerr != nil {
		return jerr
	}
	fmt.Fprintln(os.Stdout, string(data))
	return nil
}

// runCheck runs the three cross-rule checks and prints the report.
func runCheck(path string) error {
	cs, err := loadCase(path)
	if err != nil {
		return err
	}
	rep, err := bem.CrossCheck(cs, bem.DefaultOptions())
	if err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, rep.String())
	return nil
}

// serveHTTP wires the API routes and serves the embedded web assets.
func serveHTTP(addr string) error {
	exampleJSON, err := json.MarshalIndent(spec.ThreeBladeSpec(), "", "  ")
	if err != nil {
		return err
	}
	srv := webapi.NewServer(fs.FS(webFS), exampleJSON)
	return srv.ListenAndServe(addr)
}
