# Forest Fire Simulation

A Go simulation that measures how many trees survive a spreading forest fire at different forest densities. It writes density and average survivor data to `results.plot` and reports the density with the most surviving trees.

## Run

From this directory:

```powershell
go run .
```

By default, it tests densities from 1% to 100% in 1% steps, with 100 simulations per density on a 300-by-200 grid. Use flags to adjust the run:

```powershell
go run . -x 500 -y 300 -step 5 -runs 200 -out results.plot
```

Add `-animate` to display a fire animation at the optimal density found by the scan.

## Example

### Sample animation
![animation.png](https://github.com/TymonJs/forest/blob/main/images/forest.png)

### Sample plot
![plot.png](https://github.com/TymonJs/forest/blob/main/images/plot.png)
