<!--
tags: [ "ruby", "go", "ffi" ]
date_created: "2022-04-05T22:42:00"
date: "2022-04-05T22:42:00+02:00"
image: /static/images/gopher-portal.png
article: true
date_precision: instant
summary: "An FFI prototype that lets Ruby load a Go shared library for gradual API migration and reuse of existing tests, with possible performance overhead."
language: en
-->

<h1 class="p-name">A portal between Ruby and Go (using FFI)</h1>

Thinking about migrating some huge REST APIs from Ruby to Go, I researched how to replace the Ruby code progressively with Go code.

I ended up with an FFI prototype. Ruby loads a Go shared library, and I wrap the exported functions in Ruby classes and methods.

*Compatibility update, 26 December 2026: The example now exports a standalone Go function and resolves the library path relative to the Ruby script. This version was tested on Apple Silicon with Go 1.27.5, Ruby 2.6.10 and the ffi gem 1.17.2.*

## The Ruby side

Save this as `portal.rb`. The struct layout must match the C definition below. I keep the memory pointer in an instance variable so the string stays alive as long as the Ruby object does.

<pre class="code-scroll" tabindex="0" role="group" aria-label="Ruby: portal.rb"><code>require 'ffi'

module Portal
  extend FFI::Library

  ffi_lib File.expand_path('libexample.so', __dir__)

  class Example &lt; FFI::Struct
    # This must be completely in sync with the C struct defined in Go code.
    layout :id, :int, :prefix, :pointer

    def initialize(prefix, id)
      @prefix = FFI::MemoryPointer.from_string(prefix)
      self[:prefix] = @prefix
      self[:id] = id
    end

    # Expose the library function as a Ruby method.
    def greet
      Portal.greet(self)
    end
  end

  attach_function 'greet', [Example.by_value], :void
end

ex = Portal::Example.new('C', 137)
ex.greet</code></pre>

## The Go side

Save this as `example.go`. I define the struct in C so both sides agree on how to pass it by value.

The original example exported a method with a receiver. With Go 1.27.5, the generated C code failed to compile because `recv` was undeclared. Passing the struct as an ordinary argument to `greet` keeps the Ruby call the same.

<pre class="code-scroll" tabindex="0" role="group" aria-label="Go: example.go"><code>package main

/*
struct example {
	int ID;
	char *Prefix;
};
*/
import "C"
import "fmt"

//export greet
func greet(e C.struct_example) {
	fmt.Printf("Hello from %s-%d\n", C.GoString(e.Prefix), e.ID)
}

func main() {}</code></pre>

## The build

You’ll need Go with cgo enabled, a C compiler, Ruby and the `ffi` gem (`gem install ffi`). From the directory containing both files:

1. Compile the Go code into a shared library. Go also generates a C header.
2. Run the Ruby code.

<pre class="code-scroll" tabindex="0" role="group" aria-label="Build the library and run the Ruby script"><code>go build -buildmode=c-shared -o libexample.so example.go
ruby portal.rb</code></pre>

## The result

If we run the code, we get the following output:

<pre class="highlight">
Hello from C-137
</pre>

## The benefits

The main benefit is that we can migrate from Ruby to Go one piece at a time, until we’re ready to switch to a pure Go service.

We can also reuse our RSpec or Minitest tests. Instead of rewriting everything at once, we can check each new Go implementation against the same tests as the Ruby code it replaces.

## The (possible) drawbacks

Crossing the language boundary adds overhead to each call. I’d measure that cost before using this approach in a high-traffic service.

<picture>
  <source type="image/webp" srcset="/static/images/gopher-portal-512.webp 512w, /static/images/gopher-portal.webp 1024w" sizes="(max-width: 25rem) calc(100vw - 2.5rem), min(90vw, 42rem)">
  <img src="/static/images/gopher-portal.png" alt="Image generated with DALL-E and the prompt 'A digital illustration of a blue gopher staring to a wobbly shimmering Rick and Morty style portal. Eerie feeling, trending in artstation.'" width="1024" height="1024" loading="lazy" decoding="async">
</picture>
