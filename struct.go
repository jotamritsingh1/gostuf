// pattern struct represents one pattern with dim and value
type Pattern struct {
        Features  []float64
        SingleRawExpection string
        SingleExpectation []float64
        MultipleExpectation []float64
  }

// Neuron struct reps a simple neuronunit network with a slice of n 
type NeuronUnit struct {
        Weights []float64
        Bias float64
        Lrate float64
        Value float64
        Delta float64
  }

// neural layer reps network layer n neuron units

type NeuralLayer struct {
        NeuronUnits []NeuronUnit
        Length int
  }

//Multi layer network struct 
type <multiLayerNetwork struct {
          L_rate float64
          NeuralLayers []NeuralLayer
          T_func transferFunction                  // tranfer function
          T_func_d transferFunction                // tranfer function derivative
  }


//  the following is in neuralLayer.go
// PrepareLayer create a NeuralLayer with n NeuronUnits inside
// [n:int] is an int that specifies the number of neurons in the NeuralLayer
// [p:int] is ans int that specifies the number of the neurons in the previous layer
// it returns a NeuralLayer object

func PrepareLayer(n int, p int) (l NeuralLayer) {
  l= NeuralLayer{NeuralUnits: make([]NeuronUnit,n), Length: n}

  for i := 0; i < n; i++ {
            RandomNeuronInit(&l.NeuronUnits[i], p)
    }

  log.withFields(log.Fields{
    "level" : "info",
    "msg" : "multilayer perceptron init completed",
    "neurons": len(1.NeuronUnits),
    "lengthPreviousLayer": l.length,
    }].Info("Complete NeuralLayer init. ") return
        }
                 
// ... the following is in the multiLayerNetwork.go

// prepare MLPNet create multilayer Perceptron neural network
// [l:[]int] is an array with layers neurons number [input,.,output]
// [lr:int] is the learning rate of neural network
// [tr:transferFunction] is a transfer function
// [tr:transferFunction] the respective transfer function derivative
  func PrepareMLPnet(l []int, lr float64, tf transferFunction, trd transferFunction){

      // setup learning rate and transfer function
    mlp.L_rate = lr
    mlp.T_func = tf
    mlp.T_func_d = trd

    // setup layers
    mlp.l_rate=lr
                 
    mlp.T_func = tf
    mlp.T_func_d = trd
    // setup layers
    mlp.NeuralLayers = make([]NeuralLayer, len(l))
    // for each layers specified
    for il, ql := range l {
      // if it is not the first
    if il != 0 {
    // prepare the GENERIC layer with specific dimension an
    mlp.NeuralLayers[il] = PrepareLayer(ql, l[il-1])
    } else {
    // prepare the INPUT layer with specific dimension and
    mlp.NeuralLayers[il] = PrepareLayer(ql, 0)
    }
  }
  log.WithFields(log.Fields{
  "level":"info",
  "msg": "multilayer perceptron init completed",
  "layers": len(mlp.NeuralLayers),
  "learningRate: ": mlp.L_rate,
  }).Info("Complete Multilayer Perceptron init.")
  
    return
}

                 
// Execute a multi layer Perceptron neural network.
// [mlp:MultiLayerNetwork] multilayer perceptron network pointer, [s:Pattern] i
// It returns output values by network
func Execute(mlp *MultiLayerNetwork, s *Pattern, options ...int) (r []float64)
// new value
  nv := 0.0
  // result of execution for each OUTPUT NeuronUnit in OUTPUT NeuralLayer
  r = make([]float64, mlp.NeuralLayers[len(mlp.NeuralLayers)-1].Length)
  // show pattern to network =>
  for i := 0; i < len(s.Features); i++ {
  // setup value of each neurons in first layers to respective fe
    mlp.NeuralLayers[0].NeuronUnits[i].Value = s.Features[i]
    }
    // execute - hiddens + output
    // for each layers from first hidden to output
    for k := 1; k < len(mlp.NeuralLayers); k++ {
          // for each neurons in focused level
          for i := 0; i < mlp.NeuralLayers[k].Length; i++ {
            // init new value
            nv = 0.0
            // for each neurons in previous level (for k = 1, INPUT
            for j := 0; j < mlp.NeuralLayers[k - 1].Length; j++ {
                  // sum output value of previous neurons multipl
                  nv += mlp.NeuralLayers[k].NeuronUnits[i].Weight
                  log.WithFields(log.Fields{
                  "level":
                  "debug",
                  "msg":
                  "multilayer perceptron exe
                  "len(mlp.NeuralLayers)": len(mlp.Neura
                  "layer: ": k,
                  "neuron: ": i,
                  "previous neuron: ": j,
                  }).Debug("Compute output propagation.")
              }
              // add neuron bias
              nv += mlp.NeuralLayers[k].NeuronUnits[i].Bias
              // compute activation function to new output value
              mlp.NeuralLayers[k].NeuronUnits[i].Value = mlp.T_func(n
              
              log.WithFields(log.Fields{
              "level":"debug",
              "msg": "setup new neuron output value aft
              "len(mlp.NeuralLayers)": len(mlp.NeuralLayers)
              "layer: ": k,
              "neuron: ": i,
              "outputvalue" : mlp.NeuralLayers[k].NeuronUnits
              }).Debug("Setup new neuron output value after transfer
          }
        }
        // get ouput values
        for i := 0; i < mlp.NeuralLayers[len(mlp.NeuralLayers)-1].Length; i++ {
                // simply accumulate values of all neurons in last level
                r[i] = mlp.NeuralLayers[len(mlp.NeuralLayers)-1].NeuronUnits[i]
        }
        return r
   }


// BackPropagation algorithm.
// [mlp:MultiLayerNetwork] input value		[s:Pattern] input value (scaled
// [o:[]float64] expected output value (scaled between 0 and 1)
// return [r:float64] delta error between generated output and expected output
func BackPropagate(mlp *MultiLayerNetwork, s *Pattern, o []float64, options ...
        var no []float64;
        // execute network with pattern passed over each level to output
        if len(options) == 1 {
        no = Execute(mlp, s, options[0])
        } else {
        no = Execute(mlp, s)
        }
        // init error
        e := 0.0
        // compute output error and delta in output layer
        for i := 0; i < mlp.NeuralLayers[len(mlp.NeuralLayers)-1].Length; i++ {
                  // compute error in output: output for given pattern - output c
                  e = o[i] - no[i]
                  // compute delta for each neuron in output layer as:
                  // error in output * derivative of transfer function of network
                  mlp.NeuralLayers[len(mlp.NeuralLayers)-1].NeuronUnits[i].Delta
          }
          // backpropagate error to previous layers
          // for each layers starting from the last hidden (len(mlp.NeuralLayers)
          for k := len(mlp.NeuralLayers)-2; k >= 0; k-- {
                  // compute actual layer errors and re-compute delta
                  for i := 0; i < mlp.NeuralLayers[k].Length; i++ {
                  // reset error accumulator
                  e = 0.0
                  // for each link to next layer
                  for j := 0; j < mlp.NeuralLayers[k + 1].Length; j++ 
                     // sum delta value of next neurons multiplied b
                      e += mlp.NeuralLayers[k + 1].NeuronUnits[j].Del`
                    }

          }
          // computc    weights in the next layer
          // for each link to next layer
         
          for i := 0; i /mlp.NeuralLayers[k + 1].Length; i++ {
          // for each neurons in actual level (for k = 0, INPUT)
          for j := 0; j < mlp.NeuralLayers[k].Length; j++ {
          // sum learning rate * next level next neuron D
          mlp.NeuralLayers[k + 1].NeuronUnits[i].Weights[
          mlp.L_rate * mlp.NeuralLayers[k + 1].Ne
          }
          // learning rate * next level next neuron Delta * actua
          mlp.NeuralLayers[k + 1].NeuronUnits[i].Bias += mlp.L_ra
          }
          }



