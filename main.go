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

func loadCase(path string) (*spec.RotorSpec, error) {
	if path == "" {
		return spec.ThreeBladeSpec(), nil
	}
	return spec.LoadFile(path)
}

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

func serveHTTP(addr string) error {
	exampleJSON, err := json.MarshalIndent(spec.ThreeBladeSpec(), "", "  ")
	if err != nil {
		return err
	}
	srv := webapi.NewServer(fs.FS(webFS), exampleJSON)
	return srv.ListenAndServe(addr)
}
